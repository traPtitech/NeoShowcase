package sshserver

import (
	"bytes"
	"fmt"
	"log/slog"

	"github.com/gliderlabs/ssh"
	ssh2 "github.com/go-git/go-git/v5/plumbing/transport/ssh"
	"github.com/samber/lo"
	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/util/ds"
	"github.com/traPtitech/neoshowcase/pkg/util/fig"
	"github.com/traPtitech/neoshowcase/pkg/util/optional"
)

var (
	figWelcome string
)

func init() {
	orange, err := fig.NewTrueColorFromHexString("FF9900")
	if err != nil {
		panic(err)
	}
	var b fig.Builder
	err = b.Append("Neo", "larry3d", orange)
	if err != nil {
		panic(err)
	}
	err = b.Append("Showcase", "larry3d", fig.ColorWhite)
	if err != nil {
		panic(err)
	}
	figWelcome = b.String()
}

type SSHServer interface {
	Start() error
	Close() error

	isSSHServer()
}

type sshServer struct {
	config    domain.SSHConfig
	sshKey    *ssh2.PublicKeys
	backend   domain.Backend
	appRepo   domain.ApplicationRepository
	groupRepo domain.ApplicationGroupRepository
	userRepo  domain.UserRepository

	server *ssh.Server
}

func NewSSHServer(
	config domain.SSHConfig,
	sshKey *ssh2.PublicKeys,
	backend domain.Backend,
	appRepo domain.ApplicationRepository,
	groupRepo domain.ApplicationGroupRepository,
	userRepo domain.UserRepository,
) SSHServer {
	s := &sshServer{
		config:    config,
		sshKey:    sshKey,
		backend:   backend,
		appRepo:   appRepo,
		groupRepo: groupRepo,
		userRepo:  userRepo,
	}
	s.server = &ssh.Server{
		Addr:             fmt.Sprintf(":%d", config.Port),
		Handler:          s.handler,
		PublicKeyHandler: s.publicKeyHandler,
	}
	s.server.AddHostKey(sshKey.Signer)
	return s
}

func (s *sshServer) isSSHServer() {}

func (s *sshServer) Start() error {
	go func() {
		_ = s.server.ListenAndServe()
	}()
	return nil
}

func (s *sshServer) Close() error {
	return s.server.Close()
}

func (s *sshServer) publicKeyHandler(ctx ssh.Context, key ssh.PublicKey) bool {
	appID := ctx.User()
	slog.Debug("authenticating ssh for app", "app_id", appID)
	app, err := s.appRepo.GetApplication(ctx, appID)
	if err != nil {
		slog.Error("failed to retrieve app", "app_id", appID, "error", err)
		return false
	}
	ownerships, err := domain.GetApplicationOwnerships(ctx, s.groupRepo, []*domain.Application{app})
	if err != nil {
		slog.Error("failed to retrieve owners of app", "app_id", appID, "error", err)
		return false
	}
	admins, err := s.userRepo.GetUsers(ctx, domain.GetUserCondition{Admin: optional.From(true)})
	if err != nil {
		slog.Error("failed to retrieve admin list", "error", err)
		return false
	}

	var eligibleUsers []string
	eligibleUsers = append(eligibleUsers, ownerships[0].OwnerIDs()...)
	eligibleUsers = append(eligibleUsers, ds.Map(admins, func(u *domain.User) string { return u.ID })...)
	keys, err := s.userRepo.GetUserKeys(ctx, domain.GetUserKeyCondition{UserIDs: optional.From(eligibleUsers)})
	if err != nil {
		slog.Error("failed to retrieve user keys of app", "app_id", appID, "error", err)
		return false
	}

	marshaledKey := key.Marshal()
	return lo.ContainsBy(keys, func(userKey *domain.UserKey) bool {
		return bytes.Equal(userKey.MarshalKey(), marshaledKey)
	})
}

func (s *sshServer) handler(sess ssh.Session) {
	err := s.handle(sess)
	if err != nil {
		slog.Error("ssh handler error", "error", err)
		_, _ = sess.Write([]byte(err.Error() + "\n"))
		_ = sess.Exit(1)
		return
	}
	_ = sess.Exit(0)
}

func (s *sshServer) handle(sess ssh.Session) error {
	appID := sess.User()
	sessID := domain.NewID()
	slog.Info("new ssh connection into app", "app_id", appID, "session_id", sessID)
	defer slog.Info("closing ssh connection into app", "app_id", appID, "session_id", sessID)

	app, err := s.appRepo.GetApplication(sess.Context(), appID)
	if err != nil {
		return oops.With("app_id", appID).Wrapf(err, "retrieving app")
	}

	_, _ = sess.Write([]byte(figWelcome))
	_, _ = sess.Write([]byte{'\n'})
	_, _ = sess.Write([]byte("Welcome to NeoShowcase!\n"))
	_, _ = sess.Write([]byte{'\n'})
	_, _ = fmt.Fprintf(sess, "You are now connecting to application %s (id: %s) ...\n", app.Name, appID)
	_, _ = sess.Write([]byte{'\n'})

	cmd := sess.Command()
	if len(cmd) > 0 {
		return s.backend.ExecContainer(sess.Context(), appID, cmd, sess, sess, sess.Stderr())
	}

	_, _ = sess.Write([]byte("[1]: Launch shell process in container\n"))
	_, _ = sess.Write([]byte("[2]: Attach to main process\n"))
	_, _ = sess.Write([]byte{'\n'})

	for {
		_, _ = sess.Write([]byte("Choose [1/2] (default: 1): "))

		var resp [1]byte
		_, err = sess.Read(resp[:])
		if err != nil {
			return oops.Wrapf(err, "reading response")
		}

		_, _ = sess.Write(resp[:])
		_, _ = sess.Write([]byte{'\n'})

		switch resp[0] {
		case '1', '\n', '\r':
			_, _ = sess.Write([]byte("Launching shell...\n"))
			return s.backend.ExecContainer(sess.Context(), appID, []string{"/bin/sh"}, sess, sess, sess.Stderr())
		case '2':
			_, _ = sess.Write([]byte("Attaching to main process...\n"))
			return s.backend.AttachContainer(sess.Context(), appID, sess, sess, sess.Stderr())
		}
		_, _ = sess.Write([]byte("Option not recognized, try again.\n"))

		// check control sequence
		if resp[0] < 32 {
			return nil
		}
	}
}
