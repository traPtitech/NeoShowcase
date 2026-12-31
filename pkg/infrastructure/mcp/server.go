// Package mcp exposes scoped NeoShowcase tools over Streamable HTTP.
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

func grant(ctx context.Context) *usecase.Grant {
	return auth.TokenInfoFromContext(ctx).Extra["grant"].(*usecase.Grant)
}

func addTool[I, O any](server *mcp.Server, name, description string, readOnly bool, call func(context.Context, *usecase.Grant, I) (O, error)) {
	tool := &mcp.Tool{Name: name, Description: description, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: readOnly}}
	mcp.AddTool(server, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in I) (*mcp.CallToolResult, O, error) {
		g := grant(ctx)
		out, err := call(ctx, g, in)
		slog.InfoContext(ctx, "MCP tool call", "tool", name, "user_id", g.UserID, "token_id", g.TokenID, "success", err == nil)
		if err != nil {
			return nil, out, errors.New("resource unavailable")
		}
		return nil, out, nil
	})
}

type permissions struct {
	readBuilds          bool
	controlApplications bool
}

type controlResult struct {
	Accepted bool `json:"accepted"`
}

func newServer(s *usecase.Service, p permissions) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "neoshowcase", Version: "1"}, nil)
	addTool(server, "list_applications", "List the applications accessible with this token.", true, func(ctx context.Context, g *usecase.Grant, _ struct{}) ([]application, error) {
		apps, err := s.Applications(ctx, g, "")
		out := make([]application, 0, len(apps))
		for _, a := range apps {
			out = append(out, appStatus(a))
		}
		return out, err
	})
	addTool(server, "get_application", "Get an application's desired and current container state.", true, func(ctx context.Context, g *usecase.Grant, in applicationInput) (application, error) {
		if in.ApplicationID == "" {
			return application{}, errors.New("missing application ID")
		}
		apps, err := s.Applications(ctx, g, in.ApplicationID)
		if err != nil {
			return application{}, err
		}
		return appStatus(apps[0]), nil
	})
	if p.controlApplications {
		addTool(server, "start_application", "Start an application or restart it if already running. This fetches the repository and may deploy a new revision.", false, func(ctx context.Context, g *usecase.Grant, in applicationInput) (controlResult, error) {
			err := s.StartApplication(ctx, g, in.ApplicationID)
			return controlResult{Accepted: err == nil}, err
		})
		addTool(server, "stop_application", "Stop an application, interrupting service.", false, func(ctx context.Context, g *usecase.Grant, in applicationInput) (controlResult, error) {
			err := s.StopApplication(ctx, g, in.ApplicationID)
			return controlResult{Accepted: err == nil}, err
		})
	}
	if !p.readBuilds {
		return server
	}
	addTool(server, "list_builds", "List up to 20 most recent builds of an application, newest first.", true, func(ctx context.Context, g *usecase.Grant, in applicationInput) ([]build, error) {
		builds, err := s.Builds(ctx, g, in.ApplicationID, "")
		out := make([]build, 0, len(builds))
		for _, b := range builds {
			out = append(out, buildStatus(b))
		}
		return out, err
	})
	addTool(server, "get_build", "Get the status and timing of one application build.", true, func(ctx context.Context, g *usecase.Grant, in buildInput) (build, error) {
		if in.BuildID == "" {
			return build{}, errors.New("missing build ID")
		}
		builds, err := s.Builds(ctx, g, in.ApplicationID, in.BuildID)
		if err != nil {
			return build{}, err
		}
		return buildStatus(builds[0]), nil
	})
	return server
}

func NewHandler(s *usecase.Service, authenticator usecase.Authenticator) http.Handler {
	servers := make(map[permissions]*mcp.Server)
	for _, p := range []permissions{{}, {readBuilds: true}, {controlApplications: true}, {readBuilds: true, controlApplications: true}} {
		servers[p] = newServer(s, p)
	}
	handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		g := grant(r.Context())
		return servers[permissions{readBuilds: g.ReadBuilds, controlApplications: g.ControlApplications}]
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	// TODO: Advertise the future OAuth 2.1 authorization server via protected
	// resource metadata and include the metadata URL in the Bearer challenge.
	verify := func(ctx context.Context, key string, _ *http.Request) (*auth.TokenInfo, error) {
		g, err := authenticator.Authenticate(ctx, key)
		if errors.Is(err, usecase.ErrInvalidToken) {
			return nil, auth.ErrInvalidToken
		}
		if err != nil {
			return nil, errors.New("MCP authentication unavailable")
		}
		if g == nil || g.UserID == "" || len(g.ApplicationIDs) == 0 {
			return nil, auth.ErrInvalidToken
		}
		scopes := []string{"applications:read"}
		if g.ReadBuilds {
			scopes = append(scopes, "builds:read")
		}
		if g.ControlApplications {
			scopes = append(scopes, "applications:control")
		}
		return &auth.TokenInfo{
			UserID: g.UserID, Expiration: g.ExpiresAt, Scopes: scopes,
			Extra: map[string]any{"grant": g},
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
