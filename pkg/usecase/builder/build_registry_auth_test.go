package builder

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/domain/builder"
)

// These tests build against registry-token in compose.yaml, a registry with token authentication like the one in production.
// The token server below plays the part of the registry's token service: it grants the test robot account
// whatever it asks for in the repositories of the apps, and grants nothing to anonymous requests.

const (
	tokenRegistryAddr = "registry-token.local"
	// tokenServerAddr is where registry-token sends clients for tokens, as configured in compose.yaml.
	tokenServerAddr    = ":5001"
	tokenIssuer        = "ns-build-test"
	tokenRobotUsername = "ns-build-test-robot"
	tokenRobotPassword = "ns-build-test-robot-password"
)

var startTokenServer = sync.OnceValue(func() error {
	keyPEM, err := os.ReadFile("testdata/registry-token/token.key")
	if err != nil {
		return err
	}
	certPEM, err := os.ReadFile("testdata/registry-token/token.crt")
	if err != nil {
		return err
	}
	keyBlock, _ := pem.Decode(keyPEM)
	certBlock, _ := pem.Decode(certPEM)
	if keyBlock == nil || certBlock == nil {
		return errors.New("decoding the key and certificate of the token server")
	}
	key, err := x509.ParsePKCS8PrivateKey(keyBlock.Bytes)
	if err != nil {
		return err
	}
	ecKey, ok := key.(*ecdsa.PrivateKey)
	if !ok {
		return errors.New("the key of the token server should be an ECDSA key")
	}

	l, err := net.Listen("tcp", tokenServerAddr)
	if err != nil {
		return err
	}
	ts := &testTokenServer{key: ecKey, cert: certBlock.Bytes}
	go func() { _ = http.Serve(l, ts) }()
	return nil
})

type testTokenServer struct {
	key  *ecdsa.PrivateKey
	cert []byte
}

func (ts *testTokenServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	_ = r.ParseForm()
	// GET requests carry the credentials in basic authentication, and POST requests in the form.
	username, password, ok := r.BasicAuth()
	if !ok {
		username, password = r.PostForm.Get("username"), r.PostForm.Get("password")
	}
	var scopes []string
	for _, s := range r.Form["scope"] {
		scopes = append(scopes, strings.Fields(s)...)
	}
	if username != "" && (username != tokenRobotUsername || password != tokenRobotPassword) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	type access struct {
		Type    string   `json:"type"`
		Name    string   `json:"name"`
		Actions []string `json:"actions"`
	}
	accesses := []access{}
	if username != "" {
		for _, scope := range scopes {
			parts := strings.SplitN(scope, ":", 3)
			if len(parts) != 3 || parts[0] != "repository" {
				continue
			}
			if strings.HasPrefix(parts[1], testNamePrefix) || strings.HasPrefix(parts[1], testTmpNamePrefix) {
				accesses = append(accesses, access{Type: parts[0], Name: parts[1], Actions: strings.Split(parts[2], ",")})
			}
		}
	}

	now := time.Now()
	token, err := ts.sign(map[string]any{
		"iss":    tokenIssuer,
		"sub":    username,
		"aud":    r.Form.Get("service"),
		"exp":    now.Add(5 * time.Minute).Unix(),
		"nbf":    now.Unix(),
		"iat":    now.Unix(),
		"jti":    domain.NewID(),
		"access": accesses,
	})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"token":        token,
		"access_token": token,
		"expires_in":   300,
		"issued_at":    now.Format(time.RFC3339),
	})
}

// sign returns the JWT of the claims signed with ES256, carrying the certificate of the key that registry-token trusts.
func (ts *testTokenServer) sign(claims map[string]any) (string, error) {
	header, err := json.Marshal(map[string]any{
		"typ": "JWT",
		"alg": "ES256",
		"x5c": []string{base64.StdEncoding.EncodeToString(ts.cert)},
	})
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	signingInput := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	digest := sha256.Sum256([]byte(signingInput))
	r, s, err := ecdsa.Sign(rand.Reader, ts.key, digest[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

func prepareServiceWithTokenRegistry(t *testing.T) *ServiceImpl {
	t.Helper()
	s := prepareServiceWithRegistry(t, builder.RegistryConfig{
		Addr:     tokenRegistryAddr,
		Username: tokenRobotUsername,
		Password: tokenRobotPassword,
	})
	require.NoError(t, startTokenServer())
	return s
}

func TestBuild_ScopedRegistryAuthAllowsOwnImages(t *testing.T) {
	t.Parallel()

	s := prepareServiceWithTokenRegistry(t)

	t.Run("runtime", func(t *testing.T) {
		t.Parallel()
		runBuild(t, s, "go", &domain.BuildConfigRuntimeDockerfile{DockerfileName: "Dockerfile"}, nil)
	})
	t.Run("static", func(t *testing.T) {
		t.Parallel()
		runBuild(t, s, staticFixture, &domain.BuildConfigStaticDockerfile{
			StaticConfig:   domain.StaticConfig{ArtifactPath: "/app/dist"},
			DockerfileName: "Dockerfile",
		}, nil)
	})
}

// The build of the other app pulls the image of the app just before, so that buildkitd still holds the token
// it fetched for the image, and would hand it to the build of the other app if it accepted the session of that build
// as the same token authority.
func TestBuild_ScopedRegistryAuthDeniesImagesOfOtherApps(t *testing.T) {
	s := prepareServiceWithTokenRegistry(t)
	baseImage := firstBaseImage(t, "go")

	app := newTestApp(&domain.BuildConfigRuntimeCmd{BaseImage: baseImage})
	pushed := runAppBuild(t, s, app, "go", nil)
	image := s.destImage(app, pushed.build)

	app.Config.BuildConfig = &domain.BuildConfigRuntimeCmd{BaseImage: image}
	runAppBuild(t, s, app, "go", nil)

	otherApp := newTestApp(&domain.BuildConfigRuntimeCmd{BaseImage: image})
	st, status := buildApp(t, s, otherApp, "go", nil)
	log := string(st.logWriter.Bytes())
	require.Equal(t, domain.BuildStatusFailed, status, log)
	require.Contains(t, log, "Denied access to "+s.imageConfig.ImageName(app.ID)+": images of other apps cannot be read")
}

// The static build pushes the layers of the base image to the temporary repository of the app,
// so that pushing the same layers to the repository of the other app first tries mounting them from there,
// which the registry refuses with the token for the other app only.
func TestBuild_ScopedRegistryAuthPushesAfterMountIsRefused(t *testing.T) {
	s := prepareServiceWithTokenRegistry(t)

	runBuild(t, s, staticFixture, &domain.BuildConfigStaticDockerfile{
		StaticConfig:   domain.StaticConfig{ArtifactPath: "/app/dist"},
		DockerfileName: "Dockerfile",
	}, nil)
	runBuild(t, s, staticFixture, &domain.BuildConfigRuntimeDockerfile{DockerfileName: "Dockerfile"}, nil)
}
