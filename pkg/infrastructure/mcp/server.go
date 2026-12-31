// Package mcp exposes the read-only NeoShowcase tools over Streamable HTTP.
package mcp

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pbconvert"
	usecase "github.com/traPtitech/neoshowcase/pkg/usecase/mcp"
)

type applicationInput struct {
	ApplicationID string `json:"application_id" jsonschema:"Application ID from list_applications"`
}

type buildInput struct {
	ApplicationID string `json:"application_id"`
	BuildID       string `json:"build_id"`
}

type application struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	DesiredRunning bool   `json:"desired_running"`
	Container      string `json:"container"`
}

type build struct {
	ID            string     `json:"id"`
	ApplicationID string     `json:"application_id"`
	Status        string     `json:"status"`
	QueuedAt      time.Time  `json:"queued_at"`
	StartedAt     *time.Time `json:"started_at,omitempty"`
	FinishedAt    *time.Time `json:"finished_at,omitempty"`
}

func appStatus(a *domain.Application) application {
	return application{
		ID: a.ID, Name: a.Name, DesiredRunning: a.Running,
		Container: strings.ToLower(pbconvert.ContainerStateMapper.IntoMust(a.Container).String()),
	}
}

func buildStatus(b *domain.Build) build {
	out := build{ID: b.ID, ApplicationID: b.ApplicationID, Status: b.Status.String(), QueuedAt: b.QueuedAt}
	if b.StartedAt.Valid {
		out.StartedAt = &b.StartedAt.V
	}
	if b.FinishedAt.Valid {
		out.FinishedAt = &b.FinishedAt.V
	}
	return out
}

func grant(ctx context.Context) *domain.MCPToken {
	return auth.TokenInfoFromContext(ctx).Extra["grant"].(*domain.MCPToken)
}

func addTool[I, O any](server *mcp.Server, name, description string, call func(context.Context, *domain.MCPToken, I) (O, error)) {
	tool := &mcp.Tool{Name: name, Description: description, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}
	mcp.AddTool(server, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in I) (*mcp.CallToolResult, O, error) {
		token := grant(ctx)
		out, err := call(ctx, token, in)
		slog.InfoContext(ctx, "MCP tool call", "tool", name, "user_id", token.UserID, "token_id", token.ID, "success", err == nil)
		if err != nil {
			return nil, out, errors.New("resource unavailable")
		}
		return nil, out, nil
	})
}

func newServer(s *usecase.Service, readBuilds bool) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "neoshowcase", Version: "1"}, nil)
	addTool(server, "list_applications", "List the applications accessible with this token.", func(ctx context.Context, t *domain.MCPToken, _ struct{}) ([]application, error) {
		apps, err := s.Applications(ctx, t, "")
		out := make([]application, 0, len(apps))
		for _, a := range apps {
			out = append(out, appStatus(a))
		}
		return out, err
	})
	addTool(server, "get_application", "Get an application's desired and current container state.", func(ctx context.Context, t *domain.MCPToken, in applicationInput) (application, error) {
		if in.ApplicationID == "" {
			return application{}, errors.New("missing application ID")
		}
		apps, err := s.Applications(ctx, t, in.ApplicationID)
		if err != nil {
			return application{}, err
		}
		return appStatus(apps[0]), nil
	})
	if !readBuilds {
		return server
	}
	addTool(server, "list_builds", "List up to 20 most recent builds of an application, newest first.", func(ctx context.Context, t *domain.MCPToken, in applicationInput) ([]build, error) {
		builds, err := s.Builds(ctx, t, in.ApplicationID, "")
		out := make([]build, 0, len(builds))
		for _, b := range builds {
			out = append(out, buildStatus(b))
		}
		return out, err
	})
	addTool(server, "get_build", "Get the status and timing of one application build.", func(ctx context.Context, t *domain.MCPToken, in buildInput) (build, error) {
		if in.BuildID == "" {
			return build{}, errors.New("missing build ID")
		}
		builds, err := s.Builds(ctx, t, in.ApplicationID, in.BuildID)
		if err != nil {
			return build{}, err
		}
		return buildStatus(builds[0]), nil
	})
	return server
}

func NewHandler(s *usecase.Service) http.Handler {
	apps, builds := newServer(s, false), newServer(s, true)
	handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		if grant(r.Context()).ReadBuilds {
			return builds
		}
		return apps
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	// TODO: When an OAuth 2.1 authorization server is available, advertise it via
	// protected resource metadata and inject a verifier here. Validate the issuer,
	// this MCP endpoint's audience, token validity and scopes before dispatching tools.
	verify := func(ctx context.Context, key string, _ *http.Request) (*auth.TokenInfo, error) {
		t, err := s.Authenticate(ctx, key)
		if errors.Is(err, usecase.ErrInvalidToken) {
			return nil, auth.ErrInvalidToken
		}
		if err != nil {
			return nil, errors.New("MCP authentication unavailable")
		}
		scopes := []string{"applications:read"}
		if t.ReadBuilds {
			scopes = append(scopes, "builds:read")
		}
		return &auth.TokenInfo{
			UserID: t.UserID, Expiration: t.ExpiresAt, Scopes: scopes,
			Extra: map[string]any{"grant": t},
		}, nil
	}
	protected := auth.RequireBearerToken(verify, &auth.RequireBearerTokenOptions{Scopes: []string{"applications:read"}})(handler)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if origins := r.Header.Values("Origin"); len(origins) > 1 || len(origins) == 1 && origins[0] != "https://"+r.Host {
			http.Error(w, "invalid origin", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		protected.ServeHTTP(w, r)
	})
}
