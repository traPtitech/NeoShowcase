package gateway

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/domain/web"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository"
	"github.com/traPtitech/neoshowcase/pkg/test/testhelper"
	"github.com/traPtitech/neoshowcase/pkg/util/optional"
)

// Applications of the version before groups may nest websites of standalone applications sharing an owner.
func TestServerStart_GroupsNestedStandaloneApplications(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db := testhelper.OpenDB(t)
	user, err := repository.NewUserRepository(db).EnsureUser(ctx, "owner")
	require.NoError(t, err)
	repo := domain.NewRepository("repo", "https://example.com/repo", optional.None[domain.RepositoryAuth](), []string{user.ID})
	require.NoError(t, repository.NewGitRepositoryRepository(db).CreateRepository(ctx, repo))

	appRepo := repository.NewApplicationRepository(db)
	newApp := func(path string) *domain.Application {
		app := &domain.Application{
			ID:           domain.NewID(),
			Name:         "app" + path,
			RepositoryID: repo.ID,
			RefName:      "main",
			Commit:       domain.EmptyCommit,
			DeployType:   domain.DeployTypeRuntime,
			Container:    domain.ContainerStateMissing,
			Config: domain.ApplicationConfig{
				BuildConfig: &domain.BuildConfigRuntimeBuildpack{Context: "."},
			},
			Websites: []*domain.Website{{ID: domain.NewID(), FQDN: "svc.example.com", PathPrefix: path, HTTPPort: 80}},
			OwnerIDs: []string{user.ID},
		}
		require.NoError(t, appRepo.CreateApplication(ctx, app, nil))
		return app
	}
	front, api := newApp("/"), newApp("/api")

	s := &Server{
		APIServer: &APIServer{H2CServer: web.NewH2CServer(web.H2CConfig{SetupRoute: func(*http.ServeMux) {}})},
		DB:        db,
	}
	go func() { _ = s.Start(ctx) }()
	t.Cleanup(func() { _ = s.APIServer.Shutdown(ctx) })

	var got *domain.Application
	require.Eventually(t, func() bool {
		got, err = appRepo.GetApplication(ctx, front.ID)
		require.NoError(t, err)
		return got.GroupID.Valid
	}, 10*time.Second, 50*time.Millisecond)
	gotAPI, err := appRepo.GetApplication(ctx, api.ID)
	require.NoError(t, err)
	assert.Equal(t, got.GroupID, gotAPI.GroupID)
	group, err := repository.NewApplicationGroupRepository(db).GetApplicationGroup(ctx, got.GroupID.V)
	require.NoError(t, err)
	assert.Equal(t, []string{user.ID}, group.OwnerIDs)
}
