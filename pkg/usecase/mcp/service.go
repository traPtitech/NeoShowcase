// Package mcp enforces the permissions delegated to remote MCP clients.
package mcp

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/util/optional"
)

var ErrInvalidToken = errors.New("invalid MCP token")
var errUnavailable = errors.New("resource unavailable")

// Authenticator validates a bearer token on each request. Only issue a Grant
// for applications:read with a local user ID, explicit app IDs and an expiry.
// Return ErrInvalidToken for invalid credentials and propagate lookup failures.
type Authenticator interface {
	Authenticate(ctx context.Context, token string) (*Grant, error)
}

// Grant permits application reads subject to current NeoShowcase ownership.
type Grant struct {
	TokenID        string // Optional non-secret identifier for audit logs.
	UserID         string
	ApplicationIDs []string
	ReadBuilds     bool
	ExpiresAt      time.Time
}

type Service struct {
	apps   domain.ApplicationRepository
	builds domain.BuildRepository
}

func NewService(apps domain.ApplicationRepository, builds domain.BuildRepository) *Service {
	return &Service{apps: apps, builds: builds}
}

func (s *Service) Applications(ctx context.Context, g *Grant, id string) ([]*domain.Application, error) {
	ids := g.ApplicationIDs
	if g.UserID == "" || len(ids) == 0 {
		return nil, errUnavailable
	}
	if id != "" {
		if !slices.Contains(ids, id) {
			return nil, errUnavailable
		}
		ids = []string{id}
	}
	// IsOwner also accepts administrators. Delegation is limited to explicit owners.
	apps, err := s.apps.GetApplications(ctx, domain.GetApplicationCondition{UserID: optional.From(g.UserID), IDIn: optional.From(ids)})
	if err != nil {
		return nil, err
	}
	if id != "" && len(apps) != 1 {
		return nil, errUnavailable
	}
	return apps, nil
}

func (s *Service) Builds(ctx context.Context, g *Grant, appID, buildID string) ([]*domain.Build, error) {
	if !g.ReadBuilds || appID == "" {
		return nil, errUnavailable
	}
	if _, err := s.Applications(ctx, g, appID); err != nil {
		return nil, err
	}
	cond := domain.GetBuildCondition{ApplicationID: optional.From(appID), Limit: optional.From(20), SortAsc: optional.From(false)}
	if buildID != "" {
		cond.ID = optional.From(buildID)
	}
	builds, err := s.builds.GetBuilds(ctx, cond)
	if err != nil {
		return nil, err
	}
	if buildID != "" && len(builds) != 1 {
		return nil, errUnavailable
	}
	return builds, nil
}
