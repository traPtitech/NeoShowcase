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

const testBearerToken = "external-token"

type testAuthenticator struct {
	grant *usecase.Grant
	err   error
}

func (a *testAuthenticator) Authenticate(_ context.Context, key string) (*usecase.Grant, error) {
	if key != testBearerToken {
		return nil, usecase.ErrInvalidToken
	}
	return a.grant, a.err
}

type apps struct{ domain.ApplicationRepository }

func (apps) GetApplications(_ context.Context, c domain.GetApplicationCondition) ([]*domain.Application, error) {
	if c.UserID.V != "owner" || len(c.IDIn.V) != 1 || c.IDIn.V[0] != "shop" {
		return nil, nil
	}
	return []*domain.Application{{
		ID: "shop", Name: "Bookshop", Running: true, Container: domain.ContainerStateRunning,
		ContainerMessage: "private", OwnerIDs: []string{"private"},
	}}, nil
}

type builds struct {
	domain.BuildRepository
	empty bool
}

func (b builds) GetBuilds(_ context.Context, c domain.GetBuildCondition) ([]*domain.Build, error) {
	if b.empty || c.ApplicationID.V != "shop" || (c.ID.Valid && c.ID.V != "build") {
		return nil, nil
	}
	return []*domain.Build{{
		ID: "build", ApplicationID: "shop", Status: domain.BuildStatusSucceeded,
		QueuedAt: time.Date(2026, time.January, 15, 9, 0, 0, 0, time.UTC), ConfigHash: "private",
	}}, nil
}

type control struct{ calls []string }

func (c *control) StartApplication(_ context.Context, id string) error {
	c.calls = append(c.calls, "start "+id)
	return nil
}

func (c *control) StopApplication(_ context.Context, id string) error {
	c.calls = append(c.calls, "stop "+id)
	return nil
}

type testServer struct{ http.Handler }

func (h testServer) request(body, key, origin string) *httptest.ResponseRecorder {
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
	h.ServeHTTP(w, r)
	return w
}

const list = `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`

func (h testServer) rpc(t *testing.T, body string) string {
	t.Helper()
	w := h.request(body, testBearerToken, "")
	require.Equal(t, 200, w.Code, w.Body.String())
	require.NotContains(t, w.Body.String(), "private")
	var response struct{ Result json.RawMessage }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	require.NotEmpty(t, response.Result, w.Body.String())
	return string(response.Result)
}

type toolCatalog struct {
	name            string
	builds, control bool
	want            []string
}

var toolCatalogs = []toolCatalog{
	{"read", false, false, []string{"get_application", "list_applications"}},
	{"builds", true, false, []string{"get_application", "list_applications", "get_build", "list_builds"}},
	{"control", false, true, []string{"get_application", "list_applications", "start_application", "stop_application"}},
	{"all", true, true, []string{"get_application", "list_applications", "get_build", "list_builds", "start_application", "stop_application"}},
}

func (tc toolCatalog) handler() http.Handler {
	g := &usecase.Grant{
		UserID: "owner", ApplicationIDs: []string{"shop"}, ExpiresAt: time.Now().Add(time.Hour),
		ReadBuilds: tc.builds, ControlApplications: tc.control,
	}
	return NewHandler(usecase.NewService(apps{}, builds{}, &control{}), &testAuthenticator{grant: g})
}

func TestToolCatalog(t *testing.T) {
	for _, tc := range toolCatalogs {
		t.Run(tc.name, func(t *testing.T) {
			server := testServer{tc.handler()}
			var catalog struct {
				Tools []struct {
					Name, Title, Description string
					InputSchema              struct {
						Properties map[string]struct{ Description string }
					}
					OutputSchema struct {
						Type       string
						Properties map[string]struct{ Type string }
					}
					Annotations struct{ ReadOnlyHint, OpenWorldHint, DestructiveHint *bool }
				}
			}
			// The Go SDK accepts array results that older clients silently omit from tools/list.
			require.NoError(t, json.Unmarshal([]byte(server.rpc(t, list)), &catalog))
			var names []string
			for _, tool := range catalog.Tools {
				names = append(names, tool.Name)
				require.Equal(t, "object", tool.OutputSchema.Type, tool.Name)
				if strings.HasPrefix(tool.Name, "list_") {
					field := strings.TrimPrefix(tool.Name, "list_")
					require.Equal(t, "array", tool.OutputSchema.Properties[field].Type, tool.Name)
				}
				require.NotEmpty(t, tool.Title, tool.Name)
				require.NotEmpty(t, tool.Description, tool.Name)
				for name, param := range tool.InputSchema.Properties {
					require.NotEmpty(t, param.Description, tool.Name+"."+name)
				}
				write := tool.Name == "start_application" || tool.Name == "stop_application"
				require.Equal(t, new(!write), tool.Annotations.ReadOnlyHint, tool.Name)
				require.Equal(t, new(tool.Name == "start_application"), tool.Annotations.OpenWorldHint, tool.Name)
				if write {
					require.Equal(t, new(true), tool.Annotations.DestructiveHint, tool.Name)
				}
			}
			require.ElementsMatch(t, tc.want, names)
		})
	}
}

const listApps = `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"list_applications","arguments":{}}}`
const listBuilds = `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"list_builds","arguments":{"application_id":"shop"}}}`

func structuredContent(t *testing.T, result string) string {
	t.Helper()
	var response struct{ StructuredContent json.RawMessage }
	require.NoError(t, json.Unmarshal([]byte(result), &response))
	require.NotEmpty(t, response.StructuredContent, result)
	return string(response.StructuredContent)
}

func TestEmptyLists(t *testing.T) {
	g := &usecase.Grant{UserID: "owner", ApplicationIDs: []string{"shop"}, ReadBuilds: true, ExpiresAt: time.Now().Add(time.Hour)}
	server := testServer{NewHandler(usecase.NewService(apps{}, builds{empty: true}, nil), &testAuthenticator{grant: g})}
	require.JSONEq(t, `{"builds":[]}`, structuredContent(t, server.rpc(t, listBuilds)))
	g.ApplicationIDs = []string{"removed"}
	require.JSONEq(t, `{"applications":[]}`, structuredContent(t, server.rpc(t, listApps)))
}

func TestStreamableHTTP(t *testing.T) {
	authenticator := &testAuthenticator{grant: &usecase.Grant{UserID: "owner", ApplicationIDs: []string{"shop"}, ExpiresAt: time.Now().Add(time.Hour)}}
	operations := &control{}
	server := testServer{NewHandler(usecase.NewService(apps{}, builds{}, operations), authenticator)}
	request := server.request
	rpc := func(body string) string { return server.rpc(t, body) }
	const key = testBearerToken
	require.Equal(t, 401, request(list, "", "").Code)
	require.Equal(t, 403, request(list, key, "https://other.test").Code)
	init := rpc(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`)
	require.Contains(t, init, "neoshowcase")
	var initialized mcp.InitializeResult
	require.NoError(t, json.Unmarshal([]byte(init), &initialized))
	require.NotNil(t, initialized.Capabilities.Tools)
	require.False(t, initialized.Capabilities.Tools.ListChanged)
	require.NotNil(t, initialized.Capabilities.Prompts)
	require.False(t, initialized.Capabilities.Prompts.ListChanged)
	require.NotContains(t, rpc(list), "list_builds")
	require.JSONEq(t, `{"applications":[{"id":"shop","name":"Bookshop","desired_running":true,"container":"running"}]}`, structuredContent(t, rpc(listApps)))
	require.Contains(t, rpc(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_application","arguments":{"application_id":"shop"}}}`), "running")
	authenticator.grant.ReadBuilds = true
	require.Contains(t, rpc(list), "list_builds")
	require.JSONEq(t, `{"builds":[{"id":"build","application_id":"shop","status":"succeeded","queued_at":"2026-01-15T09:00:00Z"}]}`, structuredContent(t, rpc(listBuilds)))
	require.Contains(t, rpc(`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"get_build","arguments":{"application_id":"shop","build_id":"other"}}}`), "resource unavailable")
	const start = `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"start_application","arguments":{"application_id":"shop"}}}`
	require.NotContains(t, rpc(list), "start_application")
	require.Contains(t, request(start, key, "").Body.String(), `"error"`)
	require.Empty(t, operations.calls)
	authenticator.grant.ControlApplications = true
	authenticator.grant.ReadBuilds = false
	require.NotContains(t, rpc(list), "list_builds")
	require.Contains(t, rpc(strings.Replace(start, "shop", "other", 1)), "Check get_application before retrying")
	require.Empty(t, operations.calls)
	require.Contains(t, rpc(start), `"accepted":true`)
	require.Contains(t, rpc(strings.Replace(start, "start_application", "stop_application", 1)), `"accepted":true`)
	require.Equal(t, []string{"start shop", "stop shop"}, operations.calls)
	for _, invalid := range []*usecase.Grant{
		nil,
		{ApplicationIDs: []string{"shop"}, ExpiresAt: time.Now().Add(time.Hour)},
		{UserID: "owner", ExpiresAt: time.Now().Add(time.Hour)},
		{UserID: "owner", ApplicationIDs: []string{"shop"}, ExpiresAt: time.Now().Add(-time.Minute)},
	} {
		authenticator.grant = invalid
		require.Equal(t, 401, request(list, key, "").Code)
	}
	authenticator.grant = nil
	authenticator.err = context.DeadlineExceeded
	unavailable := request(list, key, "")
	require.Equal(t, 500, unavailable.Code)
	require.NotContains(t, unavailable.Body.String(), context.DeadlineExceeded.Error())
	authenticator.err = usecase.ErrInvalidToken
	require.Equal(t, 401, request(list, key, "").Code)
}

func TestGoSDKClientWithoutPAT(t *testing.T) {
	authenticator := &testAuthenticator{grant: &usecase.Grant{UserID: "owner", ApplicationIDs: []string{"shop"}, ExpiresAt: time.Now().Add(time.Hour)}}
	handler := NewHandler(usecase.NewService(apps{}, builds{}, nil), authenticator)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer "+testBearerToken)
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
