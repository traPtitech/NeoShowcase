package registry

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"

	"github.com/docker/cli/cli/config/types"
	"github.com/moby/buildkit/session"
	"github.com/moby/buildkit/session/auth"
	"github.com/moby/buildkit/session/auth/authprovider"
	"golang.org/x/crypto/nacl/sign"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/traPtitech/neoshowcase/pkg/domain/builder"
)

// scopedBuildkitAuth is the auth session of a buildkit solve, which lets buildkitd reach only allowedRepos in the registry.
type scopedBuildkitAuth struct {
	auth.UnimplementedAuthServer

	registry     builder.RegistryConfig
	allowedRepos []string
	onDenied     func(ctx context.Context, repos []string)
	inner        auth.AuthServer
	// key signs for the token authority of this session only. buildkitd lets a session use the tokens cached
	// for another session whose authority key it can sign with, so the key must not be shared with other solves.
	key ed25519.PrivateKey
}

// NewScopedBuildkitAuth returns the auth session of a buildkit solve, which lets buildkitd reach only allowedRepos
// (repository names without the registry address) in registry.
//
// For registry, it hands buildkitd only tokens fetched with the credentials for the scopes of allowedRepos,
// fetching the others anonymously, and never hands out the credentials themselves.
// The registry therefore has to use token authentication.
// For other hosts, buildkitd fetches anonymous tokens on its own.
//
// When a token request for registry has no scope of allowedRepos, onDenied is called with the repositories of its
// repository scopes, which may include public repositories the anonymous token can still pull.
// onDenied may be called concurrently.
func NewScopedBuildkitAuth(registry builder.RegistryConfig, allowedRepos []string, onDenied func(ctx context.Context, repos []string)) session.Attachable {
	seed := make([]byte, ed25519.SeedSize)
	_, _ = rand.Read(seed) // never returns an error
	s := &scopedBuildkitAuth{
		registry:     registry,
		allowedRepos: allowedRepos,
		onDenied:     onDenied,
		key:          ed25519.NewKeyFromSeed(seed),
	}
	s.inner = authprovider.NewDockerAuthProvider(authprovider.DockerAuthProviderConfig{
		AuthConfigProvider: s.authConfig,
	}).(auth.AuthServer)
	return s
}

func (s *scopedBuildkitAuth) Register(server *grpc.Server) {
	auth.RegisterAuthServer(server, s)
}

func (s *scopedBuildkitAuth) isRegistry(host string) bool {
	return host == s.registry.Addr
}

// authConfig decides whether a token is fetched with the credentials or anonymously:
// it gives the credentials only for tokens of the registry whose scopes are all of allowedRepos.
// FetchToken relies on this to fetch anonymously from other hosts and for requests with no scope of allowedRepos.
func (s *scopedBuildkitAuth) authConfig(_ context.Context, host string, scopes []string, _ authprovider.ExpireCachedAuthCheck) (types.AuthConfig, error) {
	if !s.isRegistry(host) || !scopesAllowed(scopes, s.allowedRepos) {
		return types.AuthConfig{}, nil
	}
	return types.AuthConfig{
		Username: s.registry.Username,
		Password: s.registry.Password,
	}, nil
}

func (s *scopedBuildkitAuth) Credentials(_ context.Context, req *auth.CredentialsRequest) (*auth.CredentialsResponse, error) {
	if s.isRegistry(req.Host) {
		return nil, status.Errorf(codes.FailedPrecondition, "registry %s must use token authentication: credentials are not shared with builds", req.Host)
	}
	return &auth.CredentialsResponse{}, nil
}

func (s *scopedBuildkitAuth) FetchToken(ctx context.Context, req *auth.FetchTokenRequest) (*auth.FetchTokenResponse, error) {
	if !s.isRegistry(req.Host) {
		return s.inner.FetchToken(ctx, req)
	}

	// The other scopes are dropped rather than refused: a push asks for the scope of the repository it mounts
	// layers from, and buildkitd falls back to uploading them only when the registry refuses the mount.
	kept, denied := partitionScopes(req.Scopes, s.allowedRepos)
	if len(kept) == 0 {
		if len(denied) > 0 {
			s.onDenied(ctx, denied)
		}
		// authConfig gives no credentials for these scopes, so the token is anonymous,
		// which still lets builds pull public repositories of the registry.
		return s.inner.FetchToken(ctx, req)
	}
	scoped := req.CloneVT()
	scoped.Scopes = kept
	return s.inner.FetchToken(ctx, scoped)
}

func (s *scopedBuildkitAuth) GetTokenAuthority(_ context.Context, req *auth.GetTokenAuthorityRequest) (*auth.GetTokenAuthorityResponse, error) {
	if !s.isRegistry(req.Host) {
		return nil, status.Errorf(codes.Unimplemented, "no token authority for %s", req.Host)
	}
	return &auth.GetTokenAuthorityResponse{PublicKey: s.key.Public().(ed25519.PublicKey)}, nil
}

func (s *scopedBuildkitAuth) VerifyTokenAuthority(_ context.Context, req *auth.VerifyTokenAuthorityRequest) (*auth.VerifyTokenAuthorityResponse, error) {
	if !s.isRegistry(req.Host) {
		return nil, status.Errorf(codes.Unimplemented, "no token authority for %s", req.Host)
	}
	priv := (*[64]byte)(s.key)
	return &auth.VerifyTokenAuthorityResponse{Signed: sign.Sign(nil, req.Payload, priv)}, nil
}
