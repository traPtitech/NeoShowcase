package mcp

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/domain"
)

type tokens struct {
	token  *domain.MCPToken
	digest []byte
}

func (r *tokens) Create(_ context.Context, t *domain.MCPToken, digest []byte) error {
	r.token = t
	r.digest = digest
	return nil
}
func (r *tokens) Find(_ context.Context, digest []byte) (*domain.MCPToken, string, error) {
	if !bytes.Equal(r.digest, digest) {
		return nil, "", nil
	}
	return r.token, "alice", nil
}
func (r *tokens) List(context.Context, string) ([]*domain.MCPToken, error) { return nil, nil }
func (r *tokens) Revoke(_ context.Context, user, id string) error {
	if r.token.UserID == user && r.token.ID == id {
		r.token = nil
	}
	return nil
}

type applications struct {
	domain.ApplicationRepository
	owned bool
}

func (a *applications) GetApplications(_ context.Context, c domain.GetApplicationCondition) ([]*domain.Application, error) {
	if a.owned && c.UserID.V == "user" && len(c.IDIn.V) == 1 && c.IDIn.V[0] == "app" {
		return []*domain.Application{{ID: "app"}}, nil
	}
	return nil, nil
}

func TestTokenLifecycle(t *testing.T) {
	ctx := t.Context()
	store := &tokens{}
	apps := &applications{owned: true}
	subject := "alice-uuid"
	svc := NewService(store, apps, nil, func(context.Context, string) (string, error) { return subject, nil })
	user := &domain.User{ID: "user", Name: "alice", Admin: true}
	for _, ids := range [][]string{nil, {"other"}, {"app", "other"}} {
		_, err := svc.Create(ctx, user, "test", ids, false, 7)
		require.Error(t, err)
	}
	for _, days := range []int{0, 31} {
		_, err := svc.Create(ctx, user, "test", []string{"app"}, false, days)
		require.Error(t, err)
	}
	key, err := svc.Create(ctx, user, "test", []string{"app"}, false, 7)
	require.NoError(t, err)
	require.NotEqual(t, []byte(key), store.digest)
	_, err = svc.Authenticate(ctx, key+"x")
	require.ErrorIs(t, err, ErrInvalidToken)
	token, err := svc.Authenticate(ctx, key)
	require.NoError(t, err)
	_, err = svc.Builds(ctx, token, "app", "")
	require.Error(t, err)
	apps.owned = false
	got, err := svc.Applications(ctx, token, "")
	require.NoError(t, err)
	require.Empty(t, got)
	_, err = svc.Applications(ctx, token, "app")
	require.Error(t, err)
	token.ReadBuilds = true
	_, err = svc.Builds(ctx, token, "app", "")
	require.Error(t, err)
	subject = "different"
	_, err = svc.Authenticate(ctx, key)
	require.ErrorIs(t, err, ErrInvalidToken)
	subject = "alice-uuid"
	token.ExpiresAt = time.Now()
	_, err = svc.Authenticate(ctx, key)
	require.ErrorIs(t, err, ErrInvalidToken)
	token.ExpiresAt = time.Now().Add(time.Hour)
	require.NoError(t, svc.Revoke(ctx, "someone", token.ID))
	_, err = svc.Authenticate(ctx, key)
	require.NoError(t, err)
	require.NoError(t, svc.Revoke(ctx, user.ID, token.ID))
	_, err = svc.Authenticate(ctx, key)
	require.ErrorIs(t, err, ErrInvalidToken)
}
