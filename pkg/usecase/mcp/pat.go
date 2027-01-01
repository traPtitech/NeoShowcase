package mcp

import (
	"context"
	"crypto/sha256"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/util/random"
)

const prefix = "nsmcp_"

// ActiveUserID returns the stable ID of an active account, or an empty ID for an inactive or unknown user.
type ActiveUserID func(ctx context.Context, name string) (string, error)

type PATService struct {
	tokens       domain.MCPTokenRepository
	access       *Service
	activeUserID ActiveUserID
}

func NewPATService(tokens domain.MCPTokenRepository, access *Service, activeUserID ActiveUserID) *PATService {
	return &PATService{tokens: tokens, access: access, activeUserID: activeUserID}
}

func grantForToken(t *domain.MCPToken) *Grant {
	return &Grant{
		TokenID: t.ID, UserID: t.UserID, ApplicationIDs: t.ApplicationIDs,
		ReadBuilds: t.HasScope(domain.MCPScopeReadBuilds), ControlApplications: t.HasScope(domain.MCPScopeControlApplications), ExpiresAt: t.ExpiresAt,
	}
}

func (s *PATService) Create(ctx context.Context, user *domain.User, name string, ids []string, readBuilds, controlApplications bool, days int) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 100 || days < 1 || days > 30 || len(ids) == 0 || len(ids) > 100 {
		return "", domain.NewError(domain.ErrorTypeBadRequest, "specify a name, 1–100 applications and a lifetime of 1–30 days", nil)
	}
	t := &domain.MCPToken{
		ID: domain.NewID(), UserID: user.ID, Name: name, ApplicationIDs: ids,
		Scopes:    domain.MCPScopes(readBuilds, controlApplications),
		ExpiresAt: time.Now().UTC().AddDate(0, 0, days),
	}
	apps, err := s.access.Applications(ctx, grantForToken(t), "")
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

func (s *PATService) List(ctx context.Context, userID string) ([]*domain.MCPToken, error) {
	return s.tokens.List(ctx, userID)
}

func (s *PATService) Revoke(ctx context.Context, userID, id string) error {
	return s.tokens.Revoke(ctx, userID, id)
}

func (s *PATService) Authenticate(ctx context.Context, key string) (*Grant, error) {
	if !strings.HasPrefix(key, prefix) {
		return nil, ErrInvalidToken
	}
	digest := sha256.Sum256([]byte(key))
	t, name, err := s.tokens.Find(ctx, digest[:])
	if err != nil {
		return nil, err
	}
	if t == nil || !t.HasScope(domain.MCPScopeReadApplications) || !time.Now().Before(t.ExpiresAt) {
		return nil, ErrInvalidToken
	}
	id, err := s.activeUserID(ctx, name)
	if err != nil {
		return nil, err
	}
	if id == "" || id != t.TraQID {
		return nil, ErrInvalidToken
	}
	return grantForToken(t), nil
}
