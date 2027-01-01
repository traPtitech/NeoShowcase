package mcp

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/domain/web"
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
	svc := NewService(apps, nil, nil)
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

type applicationControl struct {
	calls []string
}

func (c *applicationControl) StartApplication(ctx context.Context, id string) error {
	c.calls = append(c.calls, "start "+web.GetUser(ctx).ID+" "+id)
	return nil
}

func (c *applicationControl) StopApplication(ctx context.Context, id string) error {
	c.calls = append(c.calls, "stop "+web.GetUser(ctx).ID+" "+id)
	return nil
}

func TestApplicationControl(t *testing.T) {
	ctx := t.Context()
	apps := &applications{owned: true}
	control := &applicationControl{}
	svc := NewService(apps, nil, control)
	g := &Grant{UserID: "user", ApplicationIDs: []string{"app"}, ReadBuilds: true}
	for _, action := range []func(context.Context, *Grant, string) error{svc.StartApplication, svc.StopApplication} {
		g.ControlApplications = false
		require.ErrorIs(t, action(ctx, g, "app"), errUnavailable)
		g.ControlApplications = true
		require.ErrorIs(t, action(ctx, g, ""), errUnavailable)
		require.ErrorIs(t, action(ctx, g, "other"), errUnavailable)
		apps.owned = false
		require.ErrorIs(t, action(ctx, g, "app"), errUnavailable)
		apps.owned = true
	}
	require.Empty(t, control.calls)
	g.ReadBuilds = false
	require.NoError(t, svc.StartApplication(ctx, g, "app"))
	require.NoError(t, svc.StopApplication(ctx, g, "app"))
	require.Equal(t, []string{"start user app", "stop user app"}, control.calls)
}
