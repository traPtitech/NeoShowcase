package builder

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"io"
	"log/slog"
	"sync"

	"github.com/docker/cli/cli/config/types"
	"github.com/moby/buildkit/session/auth"
	"github.com/moby/buildkit/session/auth/authprovider"
	"golang.org/x/crypto/nacl/sign"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/traPtitech/neoshowcase/pkg/domain/builder"
)

// scopedRegistryAuth is the auth session of a buildkit solve for an app,
// which lets buildkitd reach only the repositories of the app in the registry of imageConfig.
//
// For the registry, it hands buildkitd only tokens fetched with the scopes of the app's repositories,
// fetching the others anonymously, and never hands out the credentials themselves.
// The registry therefore has to use token authentication.
// For other hosts, buildkitd fetches anonymous tokens on its own.
type scopedRegistryAuth struct {
	auth.UnimplementedAuthServer

	imageConfig  builder.ImageConfig
	appID        string
	allowedRepos []string
	buildLog     io.Writer
	inner        auth.AuthServer
	// key signs for the token authority of this session only. buildkitd lets a session use the tokens cached
	// for another session whose authority key it can sign with, so the key must not be shared with other solves.
	key ed25519.PrivateKey

	mu             sync.Mutex
	recordedDenied map[string]struct{}
}

var _ auth.AuthServer = (*scopedRegistryAuth)(nil)

// newScopedRegistryAuth returns the auth session for a solve that builds the app.
// It writes the requests denied to the repositories of other apps to buildLog.
func newScopedRegistryAuth(imageConfig builder.ImageConfig, appID string, buildLog io.Writer) *scopedRegistryAuth {
	seed := make([]byte, ed25519.SeedSize)
	_, _ = rand.Read(seed) // never returns an error
	s := &scopedRegistryAuth{
		imageConfig:    imageConfig,
		appID:          appID,
		allowedRepos:   imageConfig.AppRepositories(appID),
		buildLog:       buildLog,
		key:            ed25519.NewKeyFromSeed(seed),
		recordedDenied: map[string]struct{}{},
	}
	s.inner = authprovider.NewDockerAuthProvider(authprovider.DockerAuthProviderConfig{
		AuthConfigProvider: s.authConfig,
	}).(auth.AuthServer)
	return s
}

func (s *scopedRegistryAuth) Register(server *grpc.Server) {
	auth.RegisterAuthServer(server, s)
}

func (s *scopedRegistryAuth) isRegistry(host string) bool {
	return host == s.imageConfig.Registry.Addr
}

// authConfig decides whether a token is fetched with the credentials or anonymously:
// it gives the credentials only for tokens of the registry whose scopes are all of the app's repositories.
// FetchToken relies on this to fetch anonymously from other hosts and for requests with no scope of the app's repositories.
func (s *scopedRegistryAuth) authConfig(_ context.Context, host string, scopes []string, _ authprovider.ExpireCachedAuthCheck) (types.AuthConfig, error) {
	if !s.isRegistry(host) || !scopesAllowed(scopes, s.allowedRepos) {
		return types.AuthConfig{}, nil
	}
	return types.AuthConfig{
		Username: s.imageConfig.Registry.Username,
		Password: s.imageConfig.Registry.Password,
	}, nil
}

func (s *scopedRegistryAuth) Credentials(_ context.Context, req *auth.CredentialsRequest) (*auth.CredentialsResponse, error) {
	if s.isRegistry(req.Host) {
		return nil, status.Errorf(codes.FailedPrecondition, "registry %s must use token authentication: credentials are not shared with builds", req.Host)
	}
	return &auth.CredentialsResponse{}, nil
}

func (s *scopedRegistryAuth) FetchToken(ctx context.Context, req *auth.FetchTokenRequest) (*auth.FetchTokenResponse, error) {
	if !s.isRegistry(req.Host) {
		return s.inner.FetchToken(ctx, req)
	}

	// The other scopes are dropped rather than refused: a push asks for the scope of the repository it mounts
	// layers from, and buildkitd falls back to uploading them only when the registry refuses the mount.
	kept, denied := partitionScopes(req.Scopes, s.allowedRepos)
	if len(kept) == 0 {
		s.recordDenied(ctx, denied)
		// authConfig gives no credentials for these scopes, so the token is anonymous,
		// which still lets builds pull public repositories of the registry.
		return s.inner.FetchToken(ctx, req)
	}
	scoped := req.CloneVT()
	scoped.Scopes = kept
	return s.inner.FetchToken(ctx, scoped)
}

// recordDenied writes the denied repositories of other apps to the logs, once per repository.
// Repositories outside the apps are not recorded, since builds may pull public images from the registry.
func (s *scopedRegistryAuth) recordDenied(ctx context.Context, repos []string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, repo := range repos {
		if !s.imageConfig.IsAppRepository(repo) {
			continue
		}
		if _, ok := s.recordedDenied[repo]; ok {
			continue
		}
		s.recordedDenied[repo] = struct{}{}
		slog.WarnContext(ctx, "denied registry access to the repository of another app", "app_id", s.appID, "repository", repo)
		_, _ = fmt.Fprintf(s.buildLog, "[ns-builder] Denied access to %s/%s: images of other apps cannot be read from the build of this app\n", s.imageConfig.Registry.Addr, repo)
	}
}

func (s *scopedRegistryAuth) GetTokenAuthority(_ context.Context, req *auth.GetTokenAuthorityRequest) (*auth.GetTokenAuthorityResponse, error) {
	if !s.isRegistry(req.Host) {
		return nil, status.Errorf(codes.Unimplemented, "no token authority for %s", req.Host)
	}
	return &auth.GetTokenAuthorityResponse{PublicKey: s.key.Public().(ed25519.PublicKey)}, nil
}

func (s *scopedRegistryAuth) VerifyTokenAuthority(_ context.Context, req *auth.VerifyTokenAuthorityRequest) (*auth.VerifyTokenAuthorityResponse, error) {
	if !s.isRegistry(req.Host) {
		return nil, status.Errorf(codes.Unimplemented, "no token authority for %s", req.Host)
	}
	priv := (*[64]byte)(s.key)
	return &auth.VerifyTokenAuthorityResponse{Signed: sign.Sign(nil, req.Payload, priv)}, nil
}
