//go:build e2e

// This file adds the command that end-to-end tests run (dashboard/e2e/README.md). It is built with `-tags e2e` only,
// so that the fakes do not end up in the actual binary.

package main

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/samber/oops"
	"github.com/spf13/cobra"

	"github.com/traPtitech/neoshowcase/cmd/controller"
	"github.com/traPtitech/neoshowcase/cmd/gateway"
	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/observability"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/storage"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/webhook"
	"github.com/traPtitech/neoshowcase/pkg/test/fakes"
	"github.com/traPtitech/neoshowcase/pkg/usecase/apiserver"
	"github.com/traPtitech/neoshowcase/pkg/usecase/cdservice"
	"github.com/traPtitech/neoshowcase/pkg/usecase/cleaner"
	commitfetcher "github.com/traPtitech/neoshowcase/pkg/usecase/commit-fetcher"
	"github.com/traPtitech/neoshowcase/pkg/usecase/logstream"
	"github.com/traPtitech/neoshowcase/pkg/usecase/mcp"
	"github.com/traPtitech/neoshowcase/pkg/usecase/repofetcher"
	"github.com/traPtitech/neoshowcase/pkg/usecase/sshserver"
	"github.com/traPtitech/neoshowcase/pkg/usecase/systeminfo"
	"github.com/traPtitech/neoshowcase/pkg/util/discovery"
)

func init() {
	var schemaPath string
	var firstPort int
	command := &cobra.Command{
		Use:          "e2e",
		SilenceUsage: true,
		Short:        "Run the gateway and the controller with everything outside of them faked",
		Long: `Runs the gateway and the controller, with a database of their own on the server at "db" of the config, until
interrupted or until stdin is closed (so that it does not outlive the test that started it).
Prints a line of JSON with the URLs when ready.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runE2E(cmd.Context(), config, schemaPath, firstPort)
		},
	}
	command.Flags().StringVar(&schemaPath, "schema", "migrations/schema.sql", "path to the database schema")
	command.Flags().IntVar(&firstPort, "port", 20000, "first of the 7 consecutive ports to listen on")
	rootCommand.AddCommand(command)
}

func runE2E(ctx context.Context, c Config, schemaPath string, firstPort int) (err error) {
	dir, err := os.MkdirTemp("", "ns-e2e-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	c, controlPort, err := e2eConfig(c, dir, firstPort)
	if err != nil {
		return err
	}
	dropDB, err := createDatabase(ctx, c.DB, schemaPath)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, dropDB()) }()

	env, err := newE2E(c)
	if err != nil {
		return err
	}
	ctx, cancel := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	failed := make(chan error, 3)
	// Nothing is shut down gracefully: whatever was to be saved is thrown away anyway.
	serve := func(name string, start func() error) {
		go func() {
			if err := start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				failed <- oops.Wrapf(err, "%s", name)
			}
		}()
	}
	control := &http.Server{Addr: e2eAddr(controlPort), Handler: env.control.Handler()}
	serve("controller", func() error { return env.controller.Start(ctx) })
	serve("gateway", func() error { return env.gateway.Start(ctx) })
	serve("control", control.ListenAndServe)

	ports := []int{int(c.Components.Controller.Port), int(c.Components.Controller.BuilderPort), c.Components.Gateway.Port, controlPort}
	if err := waitForPorts(ctx, ports); err != nil {
		return err
	}
	go env.builder.Run(ctx)

	ready, err := json.Marshal(map[string]string{
		"api":     "http://" + e2eAddr(c.Components.Gateway.Port),
		"control": "http://" + e2eAddr(controlPort),
	})
	if err != nil {
		return err
	}
	fmt.Println(string(ready))

	go func() {
		_, _ = os.Stdin.Read(make([]byte, 1))
		cancel()
	}()
	select {
	case <-ctx.Done():
		return nil
	case err := <-failed:
		return err
	}
}

func e2eAddr(port int) string {
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
}

// e2eConfig replaces everything in the config that instances running at the same time must not share.
func e2eConfig(c Config, dir string, firstPort int) (_ Config, controlPort int, err error) {
	ports, err := portsFrom(firstPort, 7)
	if err != nil {
		return c, 0, err
	}
	c.DB.Database = "neoshowcase_e2e_" + domain.NewID()
	c.PrivateKeyFile = filepath.Join(dir, "id_ed25519")
	c.Components.Controller.Port = grpc.ControllerPort(ports[0])
	c.Components.Controller.SSH.Port = ports[1]
	c.Components.Controller.Webhook.Port = ports[2]
	c.Components.Controller.Metrics.Port = ports[3]
	c.AdditionalLinks = []*domain.AdditionalLink{{Name: "Wiki", URL: "https://wiki.example.com"}}
	c.Components.Controller.Token = "e2e"
	c.Components.Gateway.Port = ports[4]
	c.Components.Gateway.Controller.URL = "http://" + e2eAddr(ports[0])
	c.Components.Controller.BuilderPort = grpc.ControllerPort(ports[6])
	c.Components.Builder.Controller.URL = "http://" + e2eAddr(ports[6])
	c.Storage.Type = "local"
	c.Storage.Local.Dir = filepath.Join(dir, "storage")
	if err := os.Mkdir(c.Storage.Local.Dir, 0o700); err != nil {
		return c, 0, err
	}

	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		return c, 0, err
	}
	pem, err := domain.EncodePrivateKeyPem(key)
	if err != nil {
		return c, 0, err
	}
	return c, ports[5], os.WriteFile(c.PrivateKeyFile, []byte(pem), 0o600)
}

// portsFrom returns n consecutive ports. They are chosen by the caller instead of by the OS, as a port that the OS gave
// may be given to somebody else before the servers listen on it.
func portsFrom(first, n int) ([]int, error) {
	ports := make([]int, n)
	for i := range ports {
		ports[i] = first + i
		l, err := net.Listen("tcp", ":"+strconv.Itoa(ports[i]))
		if err != nil {
			return nil, err // or else the tests would be talking to whoever is there
		}
		l.Close()
	}
	return ports, nil
}

func waitForPorts(ctx context.Context, ports []int) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	for _, port := range ports {
		for {
			conn, err := net.Dial("tcp", e2eAddr(port))
			if err == nil {
				conn.Close()
				break
			}
			select {
			case <-time.After(10 * time.Millisecond):
			case <-ctx.Done():
				return oops.Wrapf(err, "waiting for port %d", port)
			}
		}
	}
	return nil
}

// createDatabase creates the database named in the config, and returns how to drop it.
func createDatabase(ctx context.Context, c repository.Config, schemaPath string) (drop func() error, err error) {
	schema, err := os.ReadFile(schemaPath)
	if err != nil {
		return nil, oops.Wrapf(err, "reading schema")
	}
	dsn := mysql.NewConfig()
	dsn.User, dsn.Passwd = c.Username, c.Password
	dsn.Net, dsn.Addr = "tcp", net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
	dsn.MultiStatements = true
	db, err := sql.Open("mysql", dsn.FormatDSN())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // for USE to have an effect on what follows

	drop = func() error {
		defer db.Close()
		_, err := db.Exec("DROP DATABASE IF EXISTS `" + c.Database + "`")
		return err
	}
	for _, statement := range []string{
		"CREATE DATABASE `" + c.Database + "`",
		"USE `" + c.Database + "`",
		string(schema),
		// Users are added when they first come, but making one an administrator is done in the database.
		"INSERT INTO users (id, name, admin) VALUES " +
			fmt.Sprintf("('%s', 'alice', 0), ('%s', 'bob', 0), ('%s', 'admin', 1)", domain.NewID(), domain.NewID(), domain.NewID()),
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return nil, errors.Join(oops.Wrapf(err, "creating database"), drop())
		}
	}
	return drop, nil
}

type e2e struct {
	controller component
	gateway    component
	builder    *fakes.Builder
	control    *fakes.Control
}

// newE2E does what wire does for the other commands (wire_gen.go: NewControllerDocker, NewGateway), but with fakes.
func newE2E(c Config) (*e2e, error) {
	privateKey, err := provideRepositoryPrivateKey(c)
	if err != nil {
		return nil, err
	}
	publicKeys, err := domain.IntoPublicKey(privateKey)
	if err != nil {
		return nil, err
	}
	files, err := storage.NewLocalStorage(c.Storage.Local.Dir)
	if err != nil {
		return nil, err
	}

	git := fakes.NewGit(publicKeys)
	logger := fakes.NewLogger()
	backend := fakes.NewBackend(
		domain.AvailableDomainSlice{
			{Domain: "*.ns.example.com", AuthAvailable: true},
			{Domain: "example.org", AuthAvailable: false},
		},
		domain.AvailablePortSlice{
			{StartPort: 39000, EndPort: 39100, Protocol: domain.PortPublicationProtocolTCP},
			{StartPort: 39000, EndPort: 39100, Protocol: domain.PortPublicationProtocolUDP},
		},
	)

	logs := logstream.NewService()
	controllerComponent, err := newE2EController(c, privateKey, files, backend, git, logs)
	if err != nil {
		return nil, err
	}
	gatewayComponent, err := newE2EGateway(c, files, git, logger)
	if err != nil {
		return nil, err
	}
	tokenAuth, err := provideTokenAuthInterceptor(c)
	if err != nil {
		return nil, err
	}
	builder := fakes.NewBuilder(provideControllerBuilderServiceClient(c, tokenAuth))
	slog.Debug("e2e environment", "database", c.DB.Database)

	return &e2e{
		controller: controllerComponent,
		gateway:    gatewayComponent,
		builder:    builder,
		control:    &fakes.Control{Git: git, Builder: builder, Backend: backend, Logger: logger, BuildLogs: logs},
	}, nil
}

func newE2EController(
	c Config,
	privateKey domain.PrivateKey,
	files domain.Storage,
	backend domain.Backend,
	git domain.GitService,
	logs *logstream.Service,
) (component, error) {
	cc := c.Components.Controller
	publicKeys, err := domain.IntoPublicKey(privateKey)
	if err != nil {
		return nil, err
	}
	db, err := repository.New(c.DB)
	if err != nil {
		return nil, err
	}
	appRepo := repository.NewApplicationRepository(db)
	artifactRepo := repository.NewArtifactRepository(db)
	buildRepo := repository.NewBuildRepository(db)
	envRepo := repository.NewEnvironmentRepository(db)
	gitRepo := repository.NewGitRepositoryRepository(db)

	cluster := discovery.NewCluster(discovery.NewSingleDiscoverer("127.0.0.1"))
	info := systeminfo.NewService(provideSystemInfoConfig(c), backend, appRepo, cc.SSH, publicKeys)
	metrics := observability.NewControllerMetrics()
	builderService := grpc.NewControllerBuilderService(logs, privateKey, c.Image, files, appRepo, artifactRepo,
		repository.NewRuntimeImageRepository(db), buildRepo, envRepo, gitRepo, metrics)
	ssgenService := grpc.NewControllerSSGenService()
	cd, err := cdservice.NewService(cluster, cc.Port, appRepo, buildRepo, envRepo, backend, builderService,
		cdservice.NewAppDeployHelper(cluster, backend, appRepo, buildRepo, envRepo,
			repository.NewWebsiteRepository(db), ssgenService, c.Image),
		cdservice.NewContainerStateMutator(cluster, appRepo, backend), metrics)
	if err != nil {
		return nil, err
	}
	commitFetcher, err := commitfetcher.NewService(cluster, appRepo, buildRepo, gitRepo,
		repository.NewRepositoryCommitRepository(db), git)
	if err != nil {
		return nil, err
	}
	fetcher, err := repofetcher.NewService(cluster, appRepo, gitRepo, cd, commitFetcher, git)
	if err != nil {
		return nil, err
	}
	tokenAuth, err := provideTokenAuthInterceptor(c)
	if err != nil {
		return nil, err
	}
	api, err := provideControllerServer(c,
		grpc.NewControllerService(cc.Port, cluster, info, fetcher, cd, builderService, logs),
		builderService, ssgenService, grpc.NewLogInterceptor(), tokenAuth)
	if err != nil {
		return nil, err
	}
	cleanerService, err := cleaner.NewService(cluster, artifactRepo, appRepo, buildRepo, fakes.Registry{}, c.Image, files)
	if err != nil {
		return nil, err
	}
	return &controller.Server{
		APIServer:      api,
		DB:             db,
		Cluster:        cluster,
		Backend:        backend,
		SSHServer:      sshserver.NewSSHServer(cc.SSH, publicKeys, backend, appRepo, repository.NewUserRepository(db)),
		Webhook:        webhook.NewReceiver(cc.Webhook, gitRepo, fetcher, provideGiteaIntegrationServiceClient(c)),
		Metrics:        observability.NewMetricsServer(cc.Metrics),
		CDService:      cd,
		CommitFetcher:  commitFetcher,
		FetcherService: fetcher,
		CleanerService: cleanerService,
	}, nil
}

func newE2EGateway(c Config, files domain.Storage, git domain.GitService, logger domain.ContainerLogger) (component, error) {
	cc := c.Components.Gateway
	db, err := repository.New(c.DB)
	if err != nil {
		return nil, err
	}
	controllerClient, err := grpc.NewControllerServiceClient(cc.Controller)
	if err != nil {
		return nil, err
	}
	userRepo := repository.NewUserRepository(db)
	service, err := apiserver.NewService(
		repository.NewArtifactRepository(db),
		repository.NewRuntimeImageRepository(db),
		repository.NewApplicationRepository(db),
		repository.NewBuildRepository(db),
		repository.NewEnvironmentRepository(db),
		repository.NewGitRepositoryRepository(db),
		repository.NewRepositoryCommitRepository(db),
		userRepo,
		files,
		fakes.NewDBManager("mariadb.local", 3306),
		fakes.NewDBManager("mongodb.local", 27017),
		fakes.Metrics{},
		logger,
		controllerClient,
		fakes.Registry{},
		c.Image,
		git,
	)
	if err != nil {
		return nil, err
	}
	access := mcp.NewService(repository.NewApplicationRepository(db), repository.NewBuildRepository(db), service)
	tokens := mcp.NewPATService(
		repository.NewMCPTokenRepository(db), access,
		func(_ context.Context, name string) (string, error) { return name, nil },
	)
	auth := mcpAuth{Authenticator: tokens, PersonalTokens: tokens}
	api, err := provideGatewayServer(c,
		grpc.NewAPIServiceServer(service, auth.PersonalTokens, cc.AvatarBaseURL),
		access, auth,
		grpc.NewAuthInterceptor(userRepo, cc.AuthHeader),
		grpc.NewLogInterceptor(),
		grpc.NewCacheInterceptor(),
	)
	if err != nil {
		return nil, err
	}
	return &gateway.Server{APIServer: api, DB: db}, nil
}
