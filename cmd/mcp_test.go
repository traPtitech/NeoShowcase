package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/usecase/mcp"
)

type externalAuthenticator struct{}

func (externalAuthenticator) Authenticate(_ context.Context, key string) (*mcp.Grant, error) {
	if key != "external-token" {
		return nil, mcp.ErrInvalidToken
	}
	return &mcp.Grant{UserID: "owner", ApplicationIDs: []string{"app"}, ExpiresAt: time.Now().Add(time.Hour)}, nil
}

func TestMCPWithoutPersonalTokens(t *testing.T) {
	auth := mcpAuth{Authenticator: externalAuthenticator{}}
	mux := http.NewServeMux()
	auth.mount(mux, mcp.NewService(nil, nil, nil))
	r := httptest.NewRequest(http.MethodPost, "https://ns.test/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/json, text/event-stream")
	r.Header.Set("MCP-Protocol-Version", "2025-11-25")
	r.Header.Set("Authorization", "Bearer external-token")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "list_applications")

	api := grpc.NewAPIServiceServer(nil, auth.PersonalTokens, "")
	_, err := api.CreateMCPToken(t.Context(), &pb.CreateMCPTokenRequest{})
	require.Equal(t, connect.CodeUnimplemented, connect.CodeOf(err))
	_, err = api.GetMCPTokens(t.Context(), &emptypb.Empty{})
	require.Equal(t, connect.CodeUnimplemented, connect.CodeOf(err))
	_, err = api.RevokeMCPToken(t.Context(), &pb.RevokeMCPTokenRequest{})
	require.Equal(t, connect.CodeUnimplemented, connect.CodeOf(err))
}
