package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/util/optional"
)

func TestApplicationGroup_IsOwner(t *testing.T) {
	t.Parallel()
	g := domain.NewApplicationGroup("service", []string{"owner"})
	tests := []struct {
		name string
		user *domain.User
		want bool
	}{
		{"owner", &domain.User{ID: "owner"}, true},
		{"not owner", &domain.User{ID: "other"}, false},
		{"admin who is not an owner", &domain.User{ID: "admin", Admin: true}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, g.IsOwner(tt.user))
		})
	}
}

func TestApplication_JoinGroup(t *testing.T) {
	t.Parallel()
	app := &domain.Application{ID: "app", OwnerIDs: []string{"owner"}}
	app.JoinGroup("service")
	assert.Equal(t, optional.From("service"), app.GroupID)
	assert.Empty(t, app.OwnerIDs, "an app in a group is owned by the group, not by its own owners")
}

func TestApplication_LeaveGroup(t *testing.T) {
	t.Parallel()
	app := &domain.Application{ID: "app", GroupID: optional.From("service")}
	app.LeaveGroup([]string{"owner"})
	assert.False(t, app.GroupID.Valid)
	assert.Equal(t, []string{"owner"}, app.OwnerIDs)
}

func TestNewApplicationOwnership(t *testing.T) {
	t.Parallel()
	standalone := &domain.Application{ID: "standalone", OwnerIDs: []string{"app-owner"}}
	group := domain.NewApplicationGroup("service", []string{"group-owner"})
	inGroup := &domain.Application{ID: "in-group", GroupID: optional.From(group.ID)}

	t.Run("a standalone app is owned by its own owners", func(t *testing.T) {
		t.Parallel()
		o, err := domain.NewApplicationOwnership(standalone, optional.None[*domain.ApplicationGroup]())
		require.NoError(t, err)
		assert.Equal(t, []string{"app-owner"}, o.OwnerIDs())
		assert.True(t, o.IsOwner(&domain.User{ID: "app-owner"}))
		assert.False(t, o.IsOwner(&domain.User{ID: "group-owner"}))
	})

	t.Run("an app in a group is owned by the owners of the group", func(t *testing.T) {
		t.Parallel()
		o, err := domain.NewApplicationOwnership(inGroup, optional.From(group))
		require.NoError(t, err)
		assert.Equal(t, []string{"group-owner"}, o.OwnerIDs())
		assert.True(t, o.IsOwner(&domain.User{ID: "group-owner"}))
		assert.False(t, o.IsOwner(&domain.User{ID: "app-owner"}))
	})

	t.Run("an admin owns every app", func(t *testing.T) {
		t.Parallel()
		o, err := domain.NewApplicationOwnership(standalone, optional.None[*domain.ApplicationGroup]())
		require.NoError(t, err)
		assert.True(t, o.IsOwner(&domain.User{ID: "admin", Admin: true}))
	})

	mismatches := []struct {
		name  string
		app   *domain.Application
		group optional.Of[*domain.ApplicationGroup]
	}{
		{"a group for a standalone app", standalone, optional.From(group)},
		{"no group for an app in a group", inGroup, optional.None[*domain.ApplicationGroup]()},
		{"another group", inGroup, optional.From(domain.NewApplicationGroup("other", []string{"group-owner"}))},
	}
	for _, tt := range mismatches {
		t.Run("rejects "+tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := domain.NewApplicationOwnership(tt.app, tt.group)
			assert.Error(t, err)
		})
	}
}
