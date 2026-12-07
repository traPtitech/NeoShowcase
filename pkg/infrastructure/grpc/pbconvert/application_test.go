package pbconvert_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pbconvert"
	"github.com/traPtitech/neoshowcase/pkg/util/optional"
)

func newTestApp() *domain.Application {
	return &domain.Application{
		ID:         "app",
		DeployType: domain.DeployTypeRuntime,
		Container:  domain.ContainerStateMissing,
		Config: domain.ApplicationConfig{
			BuildConfig: &domain.BuildConfigRuntimeBuildpack{Context: "."},
		},
	}
}

func TestToPBApplication_Group(t *testing.T) {
	t.Parallel()

	t.Run("a standalone app has no group", func(t *testing.T) {
		t.Parallel()
		app := newTestApp()
		app.LeaveGroup([]string{"u1"})
		got := pbconvert.ToPBApplication(app, []string{"u1"}, nil)
		assert.Nil(t, got.GroupId)
		assert.Equal(t, []string{"u1"}, got.OwnerIds)
	})

	t.Run("an app in a group gives the group and the owners given", func(t *testing.T) {
		t.Parallel()
		app := newTestApp()
		app.JoinGroup("g1")
		got := pbconvert.ToPBApplication(app, []string{"group-owner"}, nil)
		assert.Equal(t, new("g1"), got.GroupId)
		assert.Equal(t, []string{"group-owner"}, got.OwnerIds)
	})
}

func TestFromPBApplication_Group(t *testing.T) {
	t.Parallel()
	app := newTestApp()
	app.JoinGroup("g1")
	got := pbconvert.FromPBApplication(pbconvert.ToPBApplication(app, []string{"group-owner"}, nil))
	assert.Equal(t, optional.From("g1"), got.GroupID)
	assert.Empty(t, got.OwnerIDs, "owner_ids are the owners of the group, which an app in a group does not hold")
}

func TestStartBuildRequest_Owners(t *testing.T) {
	t.Parallel()
	app := newTestApp()
	app.LeaveGroup([]string{"u1"})
	req := pbconvert.ToPBStartBuildRequest(&domain.StartBuildRequest{
		Repo:  &domain.Repository{ID: "repo", Auth: optional.From(domain.RepositoryAuth{})},
		App:   app,
		Build: &domain.Build{ID: "build"},
	})
	assert.Empty(t, req.App.OwnerIds, "the builder is not told who owns the application")
}

func TestFromPBUpdateApplicationRequest_Owners(t *testing.T) {
	t.Parallel()
	now := time.Now()

	t.Run("given owners replace the owners", func(t *testing.T) {
		t.Parallel()
		args := pbconvert.FromPBUpdateApplicationRequest(&pb.UpdateApplicationRequest{
			Id:       "app",
			OwnerIds: &pb.UpdateApplicationRequest_UpdateOwners{OwnerIds: []string{"u1", "u2"}},
		}, now)
		require.True(t, args.OwnerIDs.Valid)
		assert.Equal(t, []string{"u1", "u2"}, args.OwnerIDs.V)
	})

	t.Run("owners are left as they are unless given", func(t *testing.T) {
		t.Parallel()
		args := pbconvert.FromPBUpdateApplicationRequest(&pb.UpdateApplicationRequest{Id: "app"}, now)
		assert.False(t, args.OwnerIDs.Valid)
	})
}
