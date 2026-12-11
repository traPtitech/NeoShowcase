package registry

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/domain/builder"
)

func testHarborToken(exp time.Time, access string) string {
	return "e30." + base64.RawURLEncoding.EncodeToString(fmt.Appendf(nil, `{"exp":%d,"access":%s}`, exp.Unix(), access)) + ".c2ln"
}

func TestHarborPushToken(t *testing.T) {
	const repo = "runtime-project/app"
	const allowed = `[{"type":"repository","name":"runtime-project/app","actions":["push","pull"]}]`
	const username, password = "robot$export", "robot-secret"
	now := time.Now()

	for _, tt := range []struct {
		name   string
		exp    time.Time
		access string
	}{
		{name: "exact repository and actions", exp: now.Add(30 * time.Minute), access: allowed},
		{name: "expired", exp: now.Add(-time.Minute), access: allowed},
		{name: "long-lived", exp: now.Add(24 * time.Hour), access: allowed},
		{name: "missing push", exp: now.Add(time.Minute), access: `[{"type":"repository","name":"runtime-project/app","actions":["pull"]}]`},
		{name: "extra action", exp: now.Add(time.Minute), access: `[{"type":"repository","name":"runtime-project/app","actions":["pull","push","delete"]}]`},
		{name: "wrong repository", exp: now.Add(time.Minute), access: `[{"type":"repository","name":"runtime-project/other","actions":["pull","push"]}]`},
		{name: "extra repository", exp: now.Add(time.Minute), access: strings.Replace(allowed, "]}", `]}, {"type":"repository","name":"other/repo","actions":["pull"]}`, 1)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			token := testHarborToken(tt.exp, tt.access)
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				user, pass, ok := r.BasicAuth()
				if !ok || user != username || pass != password || r.Method != http.MethodGet ||
					r.URL.Path != "/service/token" || r.URL.Query().Get("service") != "harbor-registry" ||
					r.URL.Query().Get("scope") != "repository:"+repo+":pull,push" || r.URL.Query().Has("offline_token") {
					t.Error("unexpected token request")
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]string{"token": token})
			}))
			defer server.Close()
			addr := strings.TrimPrefix(server.URL, "https://")
			registry := builder.RegistryConfig{Scheme: "https", Addr: addr, Username: username, Password: password}

			got, err := harborPushToken(t.Context(), server.Client(), registry, addr+"/"+repo+":build123")
			if tt.name == "exact repository and actions" {
				require.NoError(t, err)
				require.Equal(t, token, got)
				return
			}
			require.Error(t, err)
			require.NotContains(t, err.Error(), token)
			require.Empty(t, got)
		})
	}
}

func TestHarborPushToken_RestrictsWhereItSendsRobotCredentials(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/service/token" {
			t.Error("token request followed a redirect")
		}
		http.Redirect(w, r, "/another-endpoint", http.StatusFound)
	}))
	defer server.Close()
	addr := strings.TrimPrefix(server.URL, "https://")
	registry := builder.RegistryConfig{Scheme: "https", Addr: addr, Username: "robot", Password: "secret"}
	_, err := harborPushToken(t.Context(), server.Client(), registry, addr+"/project/app:build123")
	require.ErrorContains(t, err, "HTTP 302")

	_, err = harborPushToken(t.Context(), server.Client(), registry, "other.example/project/app:build123")
	require.ErrorContains(t, err, "destination")

	registry.Scheme = "http"
	_, err = harborPushToken(t.Context(), server.Client(), registry, addr+"/project/app:build123")
	require.ErrorContains(t, err, "HTTPS")
}
