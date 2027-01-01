package registry

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/moby/buildkit/session/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/nacl/sign"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/traPtitech/neoshowcase/pkg/domain/builder"
)

const testOtherHost = "docker.io"

type tokenRequest struct {
	username string
	scopes   []string
}

// tokenServer is a token server of the registry token authentication that records the requests.
type tokenServer struct {
	*httptest.Server

	mu       sync.Mutex
	requests []tokenRequest
}

func newTokenServer(t *testing.T) *tokenServer {
	t.Helper()
	ts := &tokenServer{}
	ts.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req tokenRequest
		switch r.Method {
		case http.MethodGet:
			req.username, _, _ = r.BasicAuth()
			req.scopes = splitScopes(r.URL.Query()["scope"])
		case http.MethodPost:
			_ = r.ParseForm()
			req.username = r.PostForm.Get("username")
			req.scopes = splitScopes(r.PostForm["scope"])
		}
		ts.mu.Lock()
		ts.requests = append(ts.requests, req)
		ts.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"token": "token", "access_token": "token", "expires_in": 300})
	}))
	t.Cleanup(ts.Close)
	return ts
}

func (ts *tokenServer) lastRequest(t *testing.T) tokenRequest {
	t.Helper()
	ts.mu.Lock()
	defer ts.mu.Unlock()
	require.NotEmpty(t, ts.requests)
	return ts.requests[len(ts.requests)-1]
}

// host returns the address of the token server, which the tests use as the address of the registry.
func (ts *tokenServer) host() string {
	return strings.TrimPrefix(ts.URL, "http://")
}

var testAllowedRepos = []string{"ns-apps/abc", "ns-apps-tmp/abc"}

func testRegistryConfig(addr string) builder.RegistryConfig {
	return builder.RegistryConfig{
		Scheme:   "http",
		Addr:     addr,
		Username: "robot",
		Password: "password",
	}
}

func newTestBuildkitAuth(addr string, onDenied func(ctx context.Context, repos []string)) auth.AuthServer {
	if onDenied == nil {
		onDenied = func(context.Context, []string) {}
	}
	return NewScopedBuildkitAuth(testRegistryConfig(addr), testAllowedRepos, onDenied).(auth.AuthServer)
}

func fetchToken(t *testing.T, p auth.AuthServer, ts *tokenServer, scopes ...string) tokenRequest {
	t.Helper()
	_, err := p.FetchToken(context.Background(), &auth.FetchTokenRequest{
		Host:    ts.host(),
		Realm:   ts.URL + "/token",
		Service: "registry",
		Scopes:  scopes,
	})
	require.NoError(t, err)
	return ts.lastRequest(t)
}

func TestScopedBuildkitAuth_FetchToken(t *testing.T) {
	ts := newTokenServer(t)
	p := newTestBuildkitAuth(ts.host(), nil)

	t.Run("fetches the token of the allowed repositories with the credentials", func(t *testing.T) {
		req := fetchToken(t, p, ts, "repository:ns-apps/abc:pull,push", "repository:ns-apps-tmp/abc:pull")
		assert.Equal(t, "robot", req.username)
		assert.ElementsMatch(t, []string{"repository:ns-apps/abc:pull,push", "repository:ns-apps-tmp/abc:pull"}, req.scopes)
	})

	t.Run("drops the scopes of other repositories", func(t *testing.T) {
		scopes := []string{"repository:ns-apps/abc:pull,push", "repository:ns-apps/xyz:pull"}
		req := fetchToken(t, p, ts, scopes...)
		assert.Equal(t, "robot", req.username)
		assert.Equal(t, []string{"repository:ns-apps/abc:pull,push"}, req.scopes)
		assert.Equal(t, []string{"repository:ns-apps/abc:pull,push", "repository:ns-apps/xyz:pull"}, scopes)
	})

	t.Run("fetches anonymously when no scope is of the allowed repositories", func(t *testing.T) {
		req := fetchToken(t, p, ts, "repository:ns-apps/xyz:pull")
		assert.Empty(t, req.username)
		assert.Equal(t, []string{"repository:ns-apps/xyz:pull"}, req.scopes)
	})

	t.Run("fetches anonymously for public repositories", func(t *testing.T) {
		req := fetchToken(t, p, ts, "repository:library/node:pull")
		assert.Empty(t, req.username)
	})

	t.Run("fetches anonymously from other hosts even for the allowed repositories", func(t *testing.T) {
		p := newTestBuildkitAuth("registry.ns.trap.jp", nil)
		req := fetchToken(t, p, ts, "repository:ns-apps/abc:pull")
		assert.Empty(t, req.username)
	})
}

func TestScopedBuildkitAuth_ReportsDeniedRepositories(t *testing.T) {
	ts := newTokenServer(t)
	var mu sync.Mutex
	var denied [][]string
	p := newTestBuildkitAuth(ts.host(), func(_ context.Context, repos []string) {
		mu.Lock()
		defer mu.Unlock()
		denied = append(denied, repos)
	})

	fetchToken(t, p, ts, "repository:ns-apps/xyz:pull", "repository:library/node:pull")
	fetchToken(t, p, ts, "repository:ns-apps/abc:pull,push", "repository:ns-apps-tmp/def:pull")
	fetchToken(t, p, ts, "registry:catalog:*")

	assert.Equal(t, [][]string{{"ns-apps/xyz", "library/node"}}, denied)
}

func TestScopedBuildkitAuth_DoesNotReportOtherHosts(t *testing.T) {
	ts := newTokenServer(t)
	reported := false
	p := newTestBuildkitAuth("registry.ns.trap.jp", func(context.Context, []string) { reported = true })

	fetchToken(t, p, ts, "repository:ns-apps/xyz:pull")

	assert.False(t, reported)
}

func TestScopedBuildkitAuth_TokenAuthority(t *testing.T) {
	const host = "registry.ns.trap.jp"
	p := newTestBuildkitAuth(host, nil)
	other := newTestBuildkitAuth(host, nil)
	ctx := context.Background()

	authority, err := p.GetTokenAuthority(ctx, &auth.GetTokenAuthorityRequest{Host: host})
	require.NoError(t, err)
	require.Len(t, authority.PublicKey, 32)
	pubKey := (*[32]byte)(authority.PublicKey)

	verify := func(t *testing.T, s auth.AuthServer) bool {
		t.Helper()
		payload := []byte("payload")
		resp, err := s.VerifyTokenAuthority(ctx, &auth.VerifyTokenAuthorityRequest{Host: host, Payload: payload})
		require.NoError(t, err)
		opened, ok := sign.Open(nil, resp.Signed, pubKey)
		return ok && bytes.Equal(opened, payload)
	}

	t.Run("signs with the key of the authority", func(t *testing.T) {
		assert.True(t, verify(t, p))
	})

	// buildkitd lets a session reuse the fetcher and its cached tokens of another session whose key it verifies.
	t.Run("another instance signs with another key", func(t *testing.T) {
		assert.False(t, verify(t, other))
	})

	t.Run("does not serve other hosts", func(t *testing.T) {
		_, err := p.GetTokenAuthority(ctx, &auth.GetTokenAuthorityRequest{Host: testOtherHost})
		assert.Equal(t, codes.Unimplemented, status.Code(err))
		_, err = p.VerifyTokenAuthority(ctx, &auth.VerifyTokenAuthorityRequest{Host: testOtherHost, Payload: []byte("payload")})
		assert.Equal(t, codes.Unimplemented, status.Code(err))
	})
}

func TestScopedBuildkitAuth_Credentials(t *testing.T) {
	const host = "registry.ns.trap.jp"
	p := newTestBuildkitAuth(host, nil)
	ctx := context.Background()

	t.Run("refuses to share the credentials of the registry", func(t *testing.T) {
		resp, err := p.Credentials(ctx, &auth.CredentialsRequest{Host: host})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "token authentication")
		assert.Nil(t, resp)
	})

	t.Run("has no credentials for other hosts", func(t *testing.T) {
		resp, err := p.Credentials(ctx, &auth.CredentialsRequest{Host: testOtherHost})
		require.NoError(t, err)
		assert.Empty(t, resp.Username)
		assert.Empty(t, resp.Secret)
	})
}
