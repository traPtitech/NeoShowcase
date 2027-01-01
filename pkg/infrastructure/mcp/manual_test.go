//go:build mcpmanual

package mcp

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"testing"
	"time"

	usecase "github.com/traPtitech/neoshowcase/pkg/usecase/mcp"
)

// This fixture waits for a human client, so it is excluded from normal test runs.
func TestManualMCP(t *testing.T) {
	ctx, stop := signal.NotifyContext(t.Context(), os.Interrupt)
	defer stop()
	expires := time.Now().Add(time.Hour)
	authenticator := &testAuthenticator{grant: &usecase.Grant{
		UserID: "owner", ApplicationIDs: []string{"shop"}, ReadBuilds: true, ExpiresAt: expires,
	}}
	mux := http.NewServeMux()
	mux.Handle("/mcp", NewHandler(usecase.NewService(apps{}, builds{}, nil), authenticator))
	server := httptest.NewServer(mux)
	defer server.Close()

	fmt.Println("Sample data only. Run in another terminal (Ctrl+C here to stop, expires in 1 hour):")
	fmt.Printf(`NEOSHOWCASE_LOCAL_MCP_TOKEN=%s codex -c 'mcp_servers.neoshowcase_local={url="%s/mcp",bearer_token_env_var="NEOSHOWCASE_LOCAL_MCP_TOKEN"}'`+"\n", testBearerToken, server.URL)
	select {
	case <-ctx.Done():
	case <-time.After(time.Until(expires)):
	}
}
