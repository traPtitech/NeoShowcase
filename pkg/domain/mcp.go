package domain

import (
	"context"
	"time"
)

type MCPToken struct {
	ID                  string
	UserID              string
	TraQID              string
	Name                string
	ApplicationIDs      []string
	ReadBuilds          bool
	ControlApplications bool
	ExpiresAt           time.Time
}

type MCPTokenRepository interface {
	Create(ctx context.Context, token *MCPToken, digest []byte) error
	Find(ctx context.Context, digest []byte) (*MCPToken, string, error)
	List(ctx context.Context, userID string) ([]*MCPToken, error)
	Revoke(ctx context.Context, userID, id string) error
}
