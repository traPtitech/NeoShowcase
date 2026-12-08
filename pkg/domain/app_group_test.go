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

func TestNewApplicationGroupForNested(t *testing.T) {
	t.Parallel()
	app := func(name string, ownerIDs []string, paths ...string) *domain.Application {
		websites := make([]*domain.Website, len(paths))
		for i, path := range paths {
			websites[i] = &domain.Website{FQDN: "a.example.com", PathPrefix: path}
		}
		return &domain.Application{ID: name, Name: name, Websites: websites, OwnerIDs: ownerIDs}
	}

	t.Run("named after the app at the shortest path, owned by all owners", func(t *testing.T) {
		t.Parallel()
		g := domain.NewApplicationGroupForNested([]*domain.Application{
			app("api", []string{"u2"}, "/api"),
			app("front", []string{"u1", "u2"}, "/"),
		})
		assert.Equal(t, "front", g.Name)
		assert.ElementsMatch(t, []string{"u1", "u2"}, g.OwnerIDs)
	})

	t.Run("the shallowest of the websites of an app decides its depth", func(t *testing.T) {
		t.Parallel()
		g := domain.NewApplicationGroupForNested([]*domain.Application{
			app("x", []string{"u"}, "/x"),
			app("multi", []string{"u"}, "/deep/path", "/"),
		})
		assert.Equal(t, "multi", g.Name)
	})

	t.Run("at the same depth, the name that sorts first regardless of the order", func(t *testing.T) {
		t.Parallel()
		g := domain.NewApplicationGroupForNested([]*domain.Application{
			app("zeta", []string{"u"}, "/"),
			app("alpha", []string{"u"}, "/"),
		})
		assert.Equal(t, "alpha", g.Name)
	})
}
