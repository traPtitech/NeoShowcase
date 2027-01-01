package main

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/otelconnect"
	buildkit "github.com/moby/buildkit/client"
	dockerclient "github.com/moby/moby/client"
	"github.com/samber/oops"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	authdev "github.com/traPtitech/neoshowcase/cmd/auth-dev"
	"github.com/traPtitech/neoshowcase/cmd/controller"
	"github.com/traPtitech/neoshowcase/cmd/gateway"
	cmdgiteaintegration "github.com/traPtitech/neoshowcase/cmd/gitea-integration"
	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/domain/web"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/buildpack"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/isolatedrunner"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/isolatedrunner/dockerrunner"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/isolatedrunner/k8srunner"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/log/loki"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/log/victorialogs"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/mcp"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/metrics/prometheus"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/staticserver/builtin"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/staticserver/caddy"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/storage"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/traq"
	ubuilder "github.com/traPtitech/neoshowcase/pkg/usecase/builder"
	giteaintegration "github.com/traPtitech/neoshowcase/pkg/usecase/gitea-integration"
	"github.com/traPtitech/neoshowcase/pkg/usecase/healthcheck"
	umcp "github.com/traPtitech/neoshowcase/pkg/usecase/mcp"
	"github.com/traPtitech/neoshowcase/pkg/usecase/ssgen"
	"github.com/traPtitech/neoshowcase/pkg/usecase/systeminfo"
	"github.com/traPtitech/neoshowcase/pkg/util/discovery"
)

func provideRepositoryPrivateKey(c Config) (domain.PrivateKey, error) {
	bytes, err := os.ReadFile(c.PrivateKeyFile)
	if err != nil {
		return nil, oops.Wrapf(err, "opening private key file")
	}
	return bytes, nil
}

func provideStorage(c domain.StorageConfig) (domain.Storage, error) {
	switch strings.ToLower(c.Type) {
	case "local":
		return storage.NewLocalStorage(c.Local.Dir)
	case "s3":
		return storage.NewS3Storage(c.S3.Bucket, c.S3.AccessKey, c.S3.AccessSecret, c.S3.Region, c.S3.Endpoint)
	case "swift":
		return storage.NewSwiftStorage(c.Swift.Container, c.Swift.UserName, c.Swift.APIKey, c.Swift.TenantName, c.Swift.TenantID, c.Swift.AuthURL)
	default:
		return nil, oops.Errorf("unknown storage: %s", c.Type)
	}
}

func provideAuthDevServer(c Config) *authdev.Server {
	cc := c.Components.AuthDev
	return authdev.NewServer(cc.Header, cc.Port, cc.User)
}

func provideTokenAuthInterceptor(c Config) (*grpc.TokenAuthInterceptor, error) {
	return grpc.NewTokenAuthInterceptor(
		c.Components.Controller.TokenHeader,
		c.Components.Controller.Token,
	)
}

func provideControllerBuilderServiceClient(c Config, auth *grpc.TokenAuthInterceptor) domain.ControllerBuilderServiceClient {
	return grpc.NewControllerBuilderServiceClient(
		c.Components.Builder.Controller,
		c.Components.Builder.Priority,
		auth,
	)
}

func provideBuildpackConfig(c Config) buildpack.Config {
	cc := c.Components.Builder.Buildpack
	return buildpack.Config{
		Image:       cc.Image,
		RunAs:       cc.RunAs,
		PlatformAPI: cc.PlatformAPI,
	}
}

// builderHostname returns the hostname that runners label their resources with, to reclaim them after the builder restarts.
func builderHostname() (string, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return "", oops.Wrapf(err, "getting hostname")
	}
	return hostname, nil
}

func provideK8sRunnerOptions(c Config, builderConfig *ubuilder.Config) (k8srunner.Options, error) {
	hostname, err := builderHostname()
	if err != nil {
		return k8srunner.Options{}, err
	}
	cc := c.Components.Builder.Buildpack
	return k8srunner.Options{
		Config:         cc.K8s,
		Hostname:       hostname,
		PullPolicy:     isolatedrunner.PullPolicy(cc.ImagePullPolicy),
		ActiveDeadline: builderConfig.StepTimeout,
	}, nil
}

func provideK8sRunner(restConfig *rest.Config, client *kubernetes.Clientset, opts k8srunner.Options) (*k8srunner.Runner, error) {
	runner, err := k8srunner.NewRunner(restConfig, client, opts)
	if err != nil {
		return nil, oops.Wrapf(err, "components.builder.buildpack")
	}
	return runner, nil
}

func provideDockerRunnerOptions(c Config) (dockerrunner.Options, error) {
	hostname, err := builderHostname()
	if err != nil {
		return dockerrunner.Options{}, err
	}
	cc := c.Components.Builder.Buildpack
	return dockerrunner.Options{
		Config:     cc.Docker,
		Hostname:   hostname,
		PullPolicy: isolatedrunner.PullPolicy(cc.ImagePullPolicy),
	}, nil
}

func provideDockerRunner(client *dockerclient.Client, opts dockerrunner.Options) (*dockerrunner.Runner, error) {
	runner, err := dockerrunner.NewRunner(client, opts)
	if err != nil {
		return nil, oops.Wrapf(err, "components.builder.buildpack")
	}
	return runner, nil
}

func provideDiscoverer(c Config) (discovery.Discoverer, error) {
	switch c.Components.Controller.Mode {
	case "docker":
		return discovery.NewSingleDiscoverer(c.Components.Controller.Docker.ServiceName), nil
	case "k8s", "kubernetes":
		return discovery.NewK8sDiscoverer(c.Components.Controller.K8s.ServiceName)
	}
	return nil, oops.New("unknown mode: " + c.Components.Controller.Mode)
}

func provideBuilderConfig(c Config) (*ubuilder.Config, error) {
	stepTimeoutStr := c.Components.Builder.StepTimeout
	stepTimeout, err := time.ParseDuration(stepTimeoutStr)
	if err != nil {
		return nil, oops.Wrapf(err, "parsing components.builder.stepTimeout value: %s", stepTimeoutStr)
	}
	if stepTimeout <= 0 {
		return nil, oops.Errorf("components.builder.stepTimeout must be positive: %s", stepTimeoutStr)
	}
	return &ubuilder.Config{
		StepTimeout: stepTimeout,
	}, nil
}

func provideBuildkitClient(c Config) (*buildkit.Client, error) {
	cc := c.Components.Builder
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := buildkit.New(ctx, cc.Buildkit.Address)
	if err != nil {
		return nil, oops.Wrapf(err, "initializing Buildkit Client")
	}
	return client, nil
}

func provideSystemInfoConfig(c Config) *systeminfo.ServiceConfig {
	return &systeminfo.ServiceConfig{
		AdditionalLinks: c.AdditionalLinks,
	}
}

func provideControllerServer(
	c Config,
	controllerHandler pbconnect.ControllerServiceHandler,
	builderHandler domain.ControllerBuilderService,
	ssgenHandler domain.ControllerSSGenService,
	logInterceptor *grpc.LogInterceptor,
	tokenAuth *grpc.TokenAuthInterceptor,
) (*controller.APIServer, error) {
	otelInterceptor, err := otelconnect.NewServerInterceptor(otelconnect.WithTrustRemote())
	if err != nil {
		return nil, err
	}
	wc := web.H2CConfig{
		Port: int(c.Components.Controller.Port),
		SetupRoute: func(mux *http.ServeMux) {
			// v2 interceptors apply to every service on a server, so services with
			// different interceptors get their own servers.
			controllerServer := connect.NewServer(otelInterceptor, logInterceptor.Server())
			pbconnect.RegisterControllerServiceHandler(controllerServer, controllerHandler)
			connecthttp.Mount(mux, controllerServer, connecthttp.WithReadMaxBytes(0))

			ssgenServer := connect.NewServer()
			pbconnect.RegisterControllerSSGenServiceHandler(ssgenServer, ssgenHandler)
			connecthttp.Mount(mux, ssgenServer, connecthttp.WithReadMaxBytes(0))
		},
	}
	builderWC := web.H2CConfig{
		Port: int(c.Components.Controller.BuilderPort),
		SetupRoute: func(mux *http.ServeMux) {
			builderServer := connect.NewServer(tokenAuth.Server())
			pbconnect.RegisterControllerBuilderServiceHandler(builderServer, builderHandler)
			connecthttp.Mount(mux, builderServer, connecthttp.WithReadMaxBytes(0))
		},
	}
	return &controller.APIServer{Api: web.NewH2CServer(wc), BuilderAPI: web.NewH2CServer(builderWC)}, nil
}

func provideContainerLogger(c Config) (domain.ContainerLogger, error) {
	cc := c.Components.Gateway
	switch cc.Log.Type {
	case "loki":
		return loki.NewLokiStreamer(cc.Log.Loki)
	case "victorialogs":
		return victorialogs.NewVictoriaLogsStreamer(cc.Log.VictoriaLogs)
	default:
		return nil, oops.Errorf("invalid log type: %v (supported values: loki, victorialogs)", cc.Log.Type)
	}
}

func provideMetricsService(c Config) (domain.MetricsService, error) {
	cc := c.Components.Gateway
	switch cc.Metrics.Type {
	case "prometheus":
		return prometheus.NewPromClient(cc.Metrics.Prometheus)
	default:
		return nil, oops.Errorf("invalid metrics type: %v (supported values: prometheus)", cc.Metrics.Type)
	}
}

func provideGatewayServer(
	c Config,
	appService pbconnect.APIServiceHandler,
	access *umcp.Service,
	mcpAuth mcpAuth,
	authInterceptor *grpc.AuthInterceptor,
	logInterceptor *grpc.LogInterceptor,
	cacheInterceptor *grpc.CacheInterceptor,
) (*gateway.APIServer, error) {
	otelInterceptor, err := otelconnect.NewServerInterceptor()
	if err != nil {
		return nil, err
	}
	wc := web.H2CConfig{
		Port: c.Components.Gateway.Port,
		SetupRoute: func(mux *http.ServeMux) {
			server := connect.NewServer(
				authInterceptor.Server(), // Make sure auth is the outermost interceptor
				otelInterceptor,
				logInterceptor.Server(),
				cacheInterceptor.Server(),
			)
			pbconnect.RegisterAPIServiceHandler(server, appService)
			mcpAuth.mount(mux, access)
			connecthttp.Mount(mux, server, connecthttp.WithReadMaxBytes(0))
		},
	}
	return &gateway.APIServer{H2CServer: web.NewH2CServer(wc)}, nil
}

func provideGiteaIntegrationConfig(c Config) giteaintegration.Config {
	cc := c.Components.GiteaIntegration
	return giteaintegration.Config{
		URL:             cc.URL,
		Token:           cc.Token,
		IntervalSeconds: cc.IntervalSeconds,
		Concurrency:     cc.Concurrency,
	}
}

func provideGiteaIntegrationServiceClient(c Config) domain.GiteaIntegrationServiceClient {
	if c.Components.Controller.GiteaIntegration.Enable {
		return grpc.NewGiteaIntegrationServiceClient(c.Components.Controller.GiteaIntegration.URL)
	}
	return grpc.NewGiteaIntegrationServiceClientNop()
}

func provideGiteaIntegrationAPIServer(
	c Config,
	giteaIntegrationHandler domain.GiteaIntegrationService,
) *cmdgiteaintegration.APIServer {
	wc := web.H2CConfig{
		Port: c.Components.GiteaIntegration.Port,
		SetupRoute: func(mux *http.ServeMux) {
			server := connect.NewServer()
			pbconnect.RegisterGiteaIntegrationServiceHandler(server, giteaIntegrationHandler)
			connecthttp.Mount(mux, server, connecthttp.WithReadMaxBytes(0))
		},
	}
	return &cmdgiteaintegration.APIServer{H2CServer: web.NewH2CServer(wc)}
}

func provideHealthCheckFunc(gen ssgen.GeneratorService) healthcheck.Func {
	return gen.Healthy
}

func provideStaticServer(c Config) (domain.StaticServer, error) {
	cc := c.Components.SSGen
	switch cc.Server.Type {
	case "builtIn":
		return builtin.NewServer(cc.Server.BuiltIn, cc.ArtifactsRoot), nil
	case "caddy":
		return caddy.NewServer(cc.Server.Caddy), nil
	default:
		return nil, oops.Errorf("invalid static server type: %v", cc.Server.Type)
	}
}

func provideStaticServerDocumentRootPath(c Config) domain.StaticServerDocumentRootPath {
	cc := c.Components.SSGen
	return domain.StaticServerDocumentRootPath(cc.ArtifactsRoot)
}

type mcpAuth struct {
	Authenticator  umcp.Authenticator
	PersonalTokens *umcp.PATService
}

func (a mcpAuth) mount(mux *http.ServeMux, access *umcp.Service) {
	if a.Authenticator != nil {
		mux.Handle("/mcp", mcp.NewHandler(access, a.Authenticator))
	}
}

// TODO: For OAuth 2.1, inject an Authenticator that checks issuer, audience,
// validity and scopes, maps (issuer, subject) to a local user and resolves the
// permitted application IDs. Leave PersonalTokens nil when retiring PATs.
func provideMCPAuth(c GatewayConfig, tokens domain.MCPTokenRepository, access *umcp.Service) (mcpAuth, error) {
	if !c.MCP.Enabled {
		return mcpAuth{}, nil
	}
	credential, err := os.ReadFile(c.MCP.TraQTokenFile)
	if err != nil {
		return mcpAuth{}, oops.Wrapf(err, "reading MCP traQ token file")
	}
	directory, err := traq.NewDirectory(c.MCP.TraQOrigin, string(credential))
	if err != nil {
		return mcpAuth{}, err
	}
	pat := umcp.NewPATService(tokens, access, directory.ActiveUserID)
	return mcpAuth{Authenticator: pat, PersonalTokens: pat}, nil
}
