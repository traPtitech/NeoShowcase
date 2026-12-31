// Package mcp enforces the permissions delegated to remote MCP clients.
package mcp

import (
	"context"
	"crypto/sha256"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/util/optional"
	"github.com/traPtitech/neoshowcase/pkg/util/random"
)

const prefix = "nsmcp_"

var ErrInvalidToken = errors.New("invalid MCP token")
var errUnavailable = errors.New("resource unavailable")

// ActiveUserID returns the stable ID of an active account, or an empty ID for an inactive or unknown user.
type ActiveUserID func(ctx context.Context, name string) (string, error)

type Service struct {
	tokens       domain.MCPTokenRepository
	apps         domain.ApplicationRepository
	builds       domain.BuildRepository
	activeUserID ActiveUserID
}

func NewService(tokens domain.MCPTokenRepository, apps domain.ApplicationRepository, builds domain.BuildRepository, activeUserID ActiveUserID) *Service {
	return &Service{tokens: tokens, apps: apps, builds: builds, activeUserID: activeUserID}
}

func (s *Service) Create(ctx context.Context, user *domain.User, name string, ids []string, readBuilds bool, days int) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 100 || days < 1 || days > 30 || len(ids) == 0 || len(ids) > 100 {
		return "", domain.NewError(domain.ErrorTypeBadRequest, "specify a name, 1–100 applications and a lifetime of 1–30 days", nil)
	}
	t := &domain.MCPToken{ID: domain.NewID(), UserID: user.ID, Name: name, ApplicationIDs: ids, ReadBuilds: readBuilds, ExpiresAt: time.Now().UTC().AddDate(0, 0, days)}
	apps, err := s.Applications(ctx, t, "")
	if err != nil {
		return "", err
	}
	if len(apps) != len(ids) {
		return "", domain.NewError(domain.ErrorTypeForbidden, "select only applications you own", nil)
	}
	t.TraQID, err = s.activeUserID(ctx, user.Name)
	if err != nil {
		return "", err
	}
	if t.TraQID == "" {
		return "", domain.NewError(domain.ErrorTypeForbidden, "active traQ account required", nil)
	}
	key := prefix + random.SecureGenerateHex(64)
	digest := sha256.Sum256([]byte(key))
	if err := s.tokens.Create(ctx, t, digest[:]); err != nil {
		return "", err
	}
	return key, nil
}

func (s *Service) List(ctx context.Context, userID string) ([]*domain.MCPToken, error) {
	return s.tokens.List(ctx, userID)
}

func (s *Service) Revoke(ctx context.Context, userID, id string) error {
	return s.tokens.Revoke(ctx, userID, id)
}

// TODO: When adding external access tokens, separate the grant used by Applications
// and Builds from the stored PAT. Map (issuer, subject) to a local user ID and
// resolve the permitted application IDs and operations for both token types.
// Keep current ownership checks local even when the authorization server grants a scope.
func (s *Service) Authenticate(ctx context.Context, key string) (*domain.MCPToken, error) {
	if !strings.HasPrefix(key, prefix) {
		return nil, ErrInvalidToken
	}
	digest := sha256.Sum256([]byte(key))
	t, name, err := s.tokens.Find(ctx, digest[:])
	if err != nil {
		return nil, err
	}
	if t == nil || !time.Now().Before(t.ExpiresAt) {
		return nil, ErrInvalidToken
	}
	id, err := s.activeUserID(ctx, name)
	if err != nil {
		return nil, err
	}
	if id == "" || id != t.TraQID {
		return nil, ErrInvalidToken
	}
	return t, nil
}

func (s *Service) Applications(ctx context.Context, t *domain.MCPToken, id string) ([]*domain.Application, error) {
	ids := t.ApplicationIDs
	if len(ids) == 0 {
		return nil, errUnavailable
	}
	if id != "" {
		if !slices.Contains(ids, id) {
			return nil, errUnavailable
		}
		ids = []string{id}
	}
	// IsOwner also accepts administrators. Delegation is limited to explicit owners.
	apps, err := s.apps.GetApplications(ctx, domain.GetApplicationCondition{UserID: optional.From(t.UserID), IDIn: optional.From(ids)})
	if err != nil {
		return nil, err
	}
	if id != "" && len(apps) != 1 {
		return nil, errUnavailable
	}
	return apps, nil
}

func (s *Service) Builds(ctx context.Context, t *domain.MCPToken, appID, buildID string) ([]*domain.Build, error) {
	if !t.ReadBuilds || appID == "" {
		return nil, errUnavailable
	}
	if _, err := s.Applications(ctx, t, appID); err != nil {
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
