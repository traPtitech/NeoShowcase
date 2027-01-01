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

func TestCreatePAT(t *testing.T) {
	user := &domain.User{ID: "user", Name: "alice", Admin: true}
	for _, tc := range []struct {
		name      string
		ids       []string
		days      int
		active    bool
		wantError bool
	}{
		{"minimum lifetime", []string{"app"}, 1, true, false},
		{"maximum lifetime", []string{"app"}, 30, true, false},
		{"no selection", nil, 7, true, true},
		{"admin without ownership", []string{"other"}, 7, true, true},
		{"partially owned", []string{"app", "other"}, 7, true, true},
		{"zero days", []string{"app"}, 0, true, true},
		{"too long", []string{"app"}, 31, true, true},
		{"inactive account", []string{"app"}, 7, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &tokens{}
			svc := NewPATService(store, NewService(&applications{owned: true}, nil, nil), func(context.Context, string) (string, error) {
				if !tc.active {
					return "", nil
				}
				return "alice-uuid", nil
			})
			key, err := svc.Create(t.Context(), user, "test", tc.ids, false, false, tc.days)
			if tc.wantError {
				require.Error(t, err)
				require.Empty(t, key)
				require.Nil(t, store.token)
				return
			}
			require.NoError(t, err)
			require.NotEmpty(t, key)
			require.Equal(t, []string{"applications:read"}, store.token.Scopes)
		})
	}
}

func TestPATAuthentication(t *testing.T) {
	ctx := t.Context()
	store := &tokens{}
	subject := "alice-uuid"
	var directoryErr error
	svc := NewPATService(store, NewService(&applications{owned: true}, nil, nil), func(_ context.Context, name string) (string, error) {
		require.Equal(t, "alice", name)
		return subject, directoryErr
	})
	user := &domain.User{ID: "user", Name: "alice"}
	key, err := svc.Create(ctx, user, "test", []string{"app"}, true, true, 7)
	require.NoError(t, err)
	require.NotEqual(t, []byte(key), store.digest)
	_, err = svc.Authenticate(ctx, key+"x")
	require.ErrorIs(t, err, ErrInvalidToken)
	grant, err := svc.Authenticate(ctx, key)
	require.NoError(t, err)
	require.Equal(t, &Grant{
		TokenID: store.token.ID, UserID: user.ID, ApplicationIDs: []string{"app"},
		ReadBuilds: true, ControlApplications: true, ExpiresAt: store.token.ExpiresAt,
	}, grant)

	store.token.Scopes = []string{"applications:control"}
	_, err = svc.Authenticate(ctx, key)
	require.ErrorIs(t, err, ErrInvalidToken)
	store.token.Scopes = []string{"applications:read", "unknown"}
	grant, err = svc.Authenticate(ctx, key)
	require.NoError(t, err)
	require.False(t, grant.ControlApplications)
	require.False(t, grant.ReadBuilds)

	directoryErr = context.DeadlineExceeded
	grant, err = svc.Authenticate(ctx, key)
	require.ErrorIs(t, err, directoryErr)
	require.Nil(t, grant)
	directoryErr = nil
	for _, subject = range []string{"", "different"} {
		_, err = svc.Authenticate(ctx, key)
		require.ErrorIs(t, err, ErrInvalidToken)
	}
	subject = "alice-uuid"
	store.token.ExpiresAt = time.Now()
	_, err = svc.Authenticate(ctx, key)
	require.ErrorIs(t, err, ErrInvalidToken)
	store.token.ExpiresAt = time.Now().Add(time.Hour)
	require.NoError(t, svc.Revoke(ctx, "someone", store.token.ID))
	_, err = svc.Authenticate(ctx, key)
	require.NoError(t, err)
	require.NoError(t, svc.Revoke(ctx, user.ID, store.token.ID))
	_, err = svc.Authenticate(ctx, key)
	require.ErrorIs(t, err, ErrInvalidToken)
}
