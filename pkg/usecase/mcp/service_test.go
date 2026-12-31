package mcp

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/domain"
)

type applications struct {
	domain.ApplicationRepository
	owned bool
}

func (a *applications) GetApplications(_ context.Context, c domain.GetApplicationCondition) ([]*domain.Application, error) {
	if a.owned && c.UserID.V == "user" && slices.Contains(c.IDIn.V, "app") {
		return []*domain.Application{{ID: "app"}}, nil
	}
	return nil, nil
}

func TestGrantRequiresSelectionAndCurrentOwnership(t *testing.T) {
	ctx := t.Context()
	apps := &applications{owned: true}
	svc := NewService(apps, nil)
	grant := &Grant{UserID: "user", ApplicationIDs: []string{"app"}}
	got, err := svc.Applications(ctx, grant, "app")
	require.NoError(t, err)
	require.Equal(t, "app", got[0].ID)
	_, err = svc.Builds(ctx, grant, "app", "")
	require.ErrorIs(t, err, errUnavailable)

	grant.ReadBuilds = true
	grant.ApplicationIDs = []string{"other"}
	_, err = svc.Applications(ctx, grant, "app")
	require.ErrorIs(t, err, errUnavailable)
	_, err = svc.Builds(ctx, grant, "app", "")
	require.ErrorIs(t, err, errUnavailable)

	grant.ApplicationIDs = []string{"app"}
	apps.owned = false
	got, err = svc.Applications(ctx, grant, "")
	require.NoError(t, err)
	require.Empty(t, got)
	_, err = svc.Applications(ctx, grant, "app")
	require.ErrorIs(t, err, errUnavailable)
	_, err = svc.Builds(ctx, grant, "app", "")
	require.ErrorIs(t, err, errUnavailable)
}
