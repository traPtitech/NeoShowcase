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
