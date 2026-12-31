// Package mcp exposes scoped NeoShowcase tools over Streamable HTTP.
package mcp

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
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
	ApplicationID string `json:"application_id" jsonschema:"Application ID from list_applications"`
	BuildID       string `json:"build_id" jsonschema:"Build ID from list_builds for this application"`
}

// MCP 2025-11-25 clients require an object at the root of structuredContent.
type applicationList struct {
	Applications []application `json:"applications"`
}

type buildList struct {
	Builds []build `json:"builds"`
}

type application struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	DesiredRunning bool   `json:"desired_running"`
	Container      string `json:"container"`
}

type build struct {
	ID            string    `json:"id"`
	ApplicationID string    `json:"application_id"`
	Status        string    `json:"status"`
	QueuedAt      time.Time `json:"queued_at"`
	StartedAt     time.Time `json:"started_at,omitzero"`
	FinishedAt    time.Time `json:"finished_at,omitzero"`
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
		out.StartedAt = b.StartedAt.V
	}
	if b.FinishedAt.Valid {
		out.FinishedAt = b.FinishedAt.V
	}
	return out
}

func grant(ctx context.Context) *usecase.Grant {
	return auth.TokenInfoFromContext(ctx).Extra["grant"].(*usecase.Grant)
}

func readTool(name, title, description string) *mcp.Tool {
	return &mcp.Tool{Name: name, Title: title, Description: description, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)}}
}

// A nil slice would infer ["null", "array"], which some clients cannot represent.
// Both list handlers allocate their results even when there are no matches.
func listSchema[T any](field string) *jsonschema.Schema {
	schema, err := jsonschema.For[T](nil)
	if err != nil {
		panic(err)
	}
	items := schema.Properties[field]
	items.Type = "array"
	items.Types = nil
	return schema
}

func addTool[I, O any](server *mcp.Server, tool *mcp.Tool, call func(context.Context, *usecase.Grant, I) (O, error)) {
	mcp.AddTool(server, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in I) (*mcp.CallToolResult, O, error) {
		g := grant(ctx)
		out, err := call(ctx, g, in)
		logger := slog.Default()
		if app, ok := any(in).(applicationInput); ok && slices.Contains(g.ApplicationIDs, app.ApplicationID) {
			logger = logger.With("application_id", app.ApplicationID)
		}
		logger.InfoContext(ctx, "MCP tool call", "tool", tool.Name, "user_id", g.UserID, "token_id", g.TokenID, "success", err == nil)
		if err != nil {
			if !tool.Annotations.ReadOnlyHint {
				return nil, out, errors.New("resource unavailable or operation failed. Check get_application before retrying. Starting a running application restarts it")
			}
			return nil, out, errors.New("resource unavailable. Check the IDs and token permissions")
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
	// Each grant selects a fixed catalog. The SDK also serves an empty prompts/list.
	server := mcp.NewServer(&mcp.Implementation{Name: "neoshowcase", Version: "1"}, &mcp.ServerOptions{Capabilities: &mcp.ServerCapabilities{
		Tools: &mcp.ToolCapabilities{}, Prompts: &mcp.PromptCapabilities{},
	}})
	appsTool := readTool("list_applications", "List applications", "List accessible applications with IDs and current state. Use the ID to distinguish applications with the same name.")
	appsTool.OutputSchema = listSchema[applicationList]("applications")
	addTool(server, appsTool, func(ctx context.Context, g *usecase.Grant, _ struct{}) (applicationList, error) {
		apps, err := s.Applications(ctx, g, "")
		out := make([]application, 0, len(apps))
		for _, a := range apps {
			out = append(out, appStatus(a))
		}
		return applicationList{Applications: out}, err
	})
	addTool(server, readTool("get_application", "Get application status", "Get the desired running state and current container state. Container state applies only to runtime applications."), func(ctx context.Context, g *usecase.Grant, in applicationInput) (application, error) {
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
		addTool(server, &mcp.Tool{
			Name: "start_application", Title: "Start or restart application",
			Description: "Start an application or restart it if running. Refreshing the repository can also trigger deployments for other applications sharing it. Check get_application after the request.",
			Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), OpenWorldHint: new(true)},
		}, func(ctx context.Context, g *usecase.Grant, in applicationInput) (controlResult, error) {
			err := s.StartApplication(ctx, g, in.ApplicationID)
			return controlResult{Accepted: err == nil}, err
		})
		addTool(server, &mcp.Tool{
			Name: "stop_application", Title: "Stop application",
			Description: "Stop an application, interrupting service. Check get_application after the request.",
			Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), OpenWorldHint: new(false)},
		}, func(ctx context.Context, g *usecase.Grant, in applicationInput) (controlResult, error) {
			err := s.StopApplication(ctx, g, in.ApplicationID)
			return controlResult{Accepted: err == nil}, err
		})
	}
	if !p.readBuilds {
		return server
	}
	buildsTool := readTool("list_builds", "List builds", "List up to 20 recent builds, newest first. Use a returned build ID with get_build.")
	buildsTool.OutputSchema = listSchema[buildList]("builds")
	addTool(server, buildsTool, func(ctx context.Context, g *usecase.Grant, in applicationInput) (buildList, error) {
		builds, err := s.Builds(ctx, g, in.ApplicationID, "")
		out := make([]build, 0, len(builds))
		for _, b := range builds {
			out = append(out, buildStatus(b))
		}
		return buildList{Builds: out}, err
	})
	addTool(server, readTool("get_build", "Get build status", "Get the status and timing of one build belonging to the specified application."), func(ctx context.Context, g *usecase.Grant, in buildInput) (build, error) {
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
		return &auth.TokenInfo{
			UserID: g.UserID, Expiration: g.ExpiresAt, Scopes: domain.MCPScopes(g.ReadBuilds, g.ControlApplications),
			Extra: map[string]any{"grant": g},
		}, nil
	}
	protected := auth.RequireBearerToken(verify, &auth.RequireBearerTokenOptions{Scopes: []string{domain.MCPScopeReadApplications}})(handler)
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
