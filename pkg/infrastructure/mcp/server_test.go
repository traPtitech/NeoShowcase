package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	usecase "github.com/traPtitech/neoshowcase/pkg/usecase/mcp"
)

type store struct {
	domain.MCPTokenRepository
	token *domain.MCPToken
}

func (r *store) Find(context.Context, []byte) (*domain.MCPToken, string, error) {
	return r.token, "alice", nil
}

type apps struct{ domain.ApplicationRepository }

func (apps) GetApplications(_ context.Context, c domain.GetApplicationCondition) ([]*domain.Application, error) {
	if c.UserID.V != "owner" || len(c.IDIn.V) != 1 || c.IDIn.V[0] != "shop" {
		return nil, nil
	}
	return []*domain.Application{{ID: "shop", Name: "Bookshop", Container: domain.ContainerStateRunning, ContainerMessage: "private", OwnerIDs: []string{"private"}}}, nil
}

type builds struct{ domain.BuildRepository }

func (builds) GetBuilds(_ context.Context, c domain.GetBuildCondition) ([]*domain.Build, error) {
	if c.ApplicationID.V != "shop" || (c.ID.Valid && c.ID.V != "build") {
		return nil, nil
	}
	return []*domain.Build{{ID: "build", ApplicationID: "shop", Status: domain.BuildStatusSucceeded, ConfigHash: "private"}}, nil
}

func TestStreamableHTTP(t *testing.T) {
	db := &store{token: &domain.MCPToken{UserID: "owner", ApplicationIDs: []string{"shop"}, ExpiresAt: time.Now().Add(time.Hour), TraQID: "uuid"}}
	svc := usecase.NewService(db, apps{}, builds{}, func(context.Context, string) (string, error) { return "uuid", nil })
	handler := NewHandler(svc)
	request := func(body, key, origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "https://ns.test/mcp", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/json, text/event-stream")
		r.Header.Set("MCP-Protocol-Version", "2025-11-25")
		r.Header.Set("X-Forwarded-User", "admin")
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if key != "" {
			r.Header.Set("Authorization", "Bearer "+key)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	const list = `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`
	const key = "nsmcp_test"
	require.Equal(t, 401, request(list, "", "").Code)
	require.Equal(t, 403, request(list, key, "https://other.test").Code)
	rpc := func(body string) string {
		w := request(body, key, "")
		require.Equal(t, 200, w.Code, w.Body.String())
		require.NotContains(t, w.Body.String(), "private")
		var response struct{ Result json.RawMessage }
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		require.NotEmpty(t, response.Result, w.Body.String())
		return string(response.Result)
	}
	require.Contains(t, rpc(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`), "neoshowcase")
	require.NotContains(t, rpc(list), "list_builds")
	require.Contains(t, rpc(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"list_applications","arguments":{}}}`), "Bookshop")
	require.Contains(t, rpc(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_application","arguments":{"application_id":"shop"}}}`), "running")
	db.token.ReadBuilds = true
	require.Contains(t, rpc(list), "list_builds")
	require.Contains(t, rpc(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"list_builds","arguments":{"application_id":"shop"}}}`), "succeeded")
	require.Contains(t, rpc(`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"get_build","arguments":{"application_id":"shop","build_id":"other"}}}`), "resource unavailable")
	db.token = nil
	require.Equal(t, 401, request(list, key, "").Code)
}

func TestGoSDKClient(t *testing.T) {
	db := &store{token: &domain.MCPToken{UserID: "owner", ApplicationIDs: []string{"shop"}, ExpiresAt: time.Now().Add(time.Hour), TraQID: "uuid"}}
	svc := usecase.NewService(db, apps{}, builds{}, func(context.Context, string) (string, error) { return "uuid", nil })
	handler := NewHandler(svc)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer nsmcp_test")
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: server.URL + "/mcp"}, nil)
	require.NoError(t, err)
	defer session.Close()
	tools, err := session.ListTools(t.Context(), nil)
	require.NoError(t, err)
	require.Len(t, tools.Tools, 2)
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "list_applications", Arguments: map[string]any{}})
	require.NoError(t, err)
	require.False(t, result.IsError)
	require.Contains(t, result.Content[0].(*mcp.TextContent).Text, "Bookshop")
	_, err = session.CallTool(t.Context(), &mcp.CallToolParams{Name: "list_builds", Arguments: map[string]any{"application_id": "shop"}})
	require.Error(t, err)
}
