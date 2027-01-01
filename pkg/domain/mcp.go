package domain

import (
	"context"
	"slices"
	"time"
)

const (
	MCPScopeReadApplications    = "applications:read"
	MCPScopeReadBuilds          = "builds:read"
	MCPScopeControlApplications = "applications:control"
)

func MCPScopes(readBuilds, controlApplications bool) []string {
	scopes := []string{MCPScopeReadApplications}
	if readBuilds {
		scopes = append(scopes, MCPScopeReadBuilds)
	}
	if controlApplications {
		scopes = append(scopes, MCPScopeControlApplications)
	}
	return scopes
}

type MCPToken struct {
	ID             string
	UserID         string
	TraQID         string
	Name           string
	ApplicationIDs []string
	Scopes         []string
	ExpiresAt      time.Time
}

func (t *MCPToken) HasScope(scope string) bool {
	return slices.Contains(t.Scopes, scope)
}

type MCPTokenRepository interface {
	Create(ctx context.Context, token *MCPToken, digest []byte) error
	Find(ctx context.Context, digest []byte) (*MCPToken, string, error)
	List(ctx context.Context, userID string) ([]*MCPToken, error)
	Revoke(ctx context.Context, userID, id string) error
}
