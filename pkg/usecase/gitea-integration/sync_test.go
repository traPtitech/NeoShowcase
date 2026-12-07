package giteaintegration

import (
	"testing"

	"code.gitea.io/sdk/gitea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository"
	"github.com/traPtitech/neoshowcase/pkg/test/testhelper"
	"github.com/traPtitech/neoshowcase/pkg/util/optional"
)

func newTestApp(repoID string) *domain.Application {
	return &domain.Application{
		ID:           domain.NewID(),
		Name:         "app",
		RepositoryID: repoID,
		RefName:      "main",
		Commit:       domain.EmptyCommit,
		DeployType:   domain.DeployTypeRuntime,
		Container:    domain.ContainerStateMissing,
		Config: domain.ApplicationConfig{
			BuildConfig: &domain.BuildConfigRuntimeBuildpack{Context: "."},
		},
	}
}

func newSyncTestIntegration(t *testing.T) (*Integration, domain.ApplicationGroupRepository) {
	t.Helper()
	db := testhelper.OpenDB(t)
	return &Integration{
		gitRepo:  repository.NewGitRepositoryRepository(db),
		appRepo:  repository.NewApplicationRepository(db),
		userRepo: repository.NewUserRepository(db),
	}, repository.NewApplicationGroupRepository(db)
}

func (i *Integration) createStandaloneApp(t *testing.T, repoID string, ownerIDs []string) *domain.Application {
	t.Helper()
	app := newTestApp(repoID)
	app.LeaveGroup(ownerIDs)
	require.NoError(t, i.appRepo.CreateApplication(t.Context(), app, nil))
	return app
}

func (i *Integration) createAppInGroup(t *testing.T, repoID string, group *domain.ApplicationGroup) *domain.Application {
	t.Helper()
	app := newTestApp(repoID)
	app.JoinGroup(group.ID)
	require.NoError(t, i.appRepo.CreateApplication(t.Context(), app, nil))
	return app
}

func (i *Integration) ownersOfApp(t *testing.T, app *domain.Application) []string {
	t.Helper()
	got, err := i.appRepo.GetApplication(t.Context(), app.ID)
	require.NoError(t, err)
	return got.OwnerIDs
}

func ownersOfGroup(t *testing.T, groupRepo domain.ApplicationGroupRepository, group *domain.ApplicationGroup) []string {
	t.Helper()
	got, err := groupRepo.GetApplicationGroup(t.Context(), group.ID)
	require.NoError(t, err)
	return got.OwnerIDs
}

// A group may hold apps of other repositories, so writers of one repository do not become owners of the group.
func TestSyncRepository_AddsWritersOnlyToStandaloneApps(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	i, groupRepo := newSyncTestIntegration(t)

	owner, err := i.userRepo.EnsureUser(ctx, "owner")
	require.NoError(t, err)
	writer, err := i.userRepo.EnsureUser(ctx, "writer")
	require.NoError(t, err)

	repoX := domain.NewRepository("org/x", "ssh://git@example.com/org/x.git", optional.None[domain.RepositoryAuth](), []string{owner.ID})
	repoY := domain.NewRepository("org/y", "ssh://git@example.com/org/y.git", optional.None[domain.RepositoryAuth](), []string{owner.ID})
	require.NoError(t, i.gitRepo.CreateRepository(ctx, repoX))
	require.NoError(t, i.gitRepo.CreateRepository(ctx, repoY))

	shared := domain.NewApplicationGroup("service", []string{owner.ID})
	require.NoError(t, groupRepo.CreateApplicationGroup(ctx, shared))
	inGroup := i.createAppInGroup(t, repoX.ID, shared)
	i.createAppInGroup(t, repoY.ID, shared)
	standalone := i.createStandaloneApp(t, repoX.ID, []string{owner.ID})
	standaloneOfY := i.createStandaloneApp(t, repoY.ID, []string{owner.ID})

	err = i.syncRepository(ctx, "org", []string{writer.ID}, &gitea.Repository{Name: "x", SSHURL: repoX.URL})
	require.NoError(t, err)

	assert.ElementsMatch(t, []string{owner.ID}, ownersOfGroup(t, groupRepo, shared), "owners of a group are left to the group owners")
	assert.Empty(t, i.ownersOfApp(t, inGroup), "an app in a group gets no owners of its own")
	assert.ElementsMatch(t, []string{owner.ID, writer.ID}, i.ownersOfApp(t, standalone))
	assert.ElementsMatch(t, []string{owner.ID}, i.ownersOfApp(t, standaloneOfY), "standalone apps of other repositories are left untouched")
}

func TestSyncRepository_RepositoryWithoutApps(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	i, _ := newSyncTestIntegration(t)

	owner, err := i.userRepo.EnsureUser(ctx, "owner")
	require.NoError(t, err)
	writer, err := i.userRepo.EnsureUser(ctx, "writer")
	require.NoError(t, err)

	empty := domain.NewRepository("org/empty", "ssh://git@example.com/org/empty.git", optional.None[domain.RepositoryAuth](), []string{owner.ID})
	other := domain.NewRepository("org/other", "ssh://git@example.com/org/other.git", optional.None[domain.RepositoryAuth](), []string{owner.ID})
	require.NoError(t, i.gitRepo.CreateRepository(ctx, empty))
	require.NoError(t, i.gitRepo.CreateRepository(ctx, other))
	standaloneOfOther := i.createStandaloneApp(t, other.ID, []string{owner.ID})

	err = i.syncRepository(ctx, "org", []string{writer.ID}, &gitea.Repository{Name: "empty", SSHURL: empty.URL})
	require.NoError(t, err)

	assert.ElementsMatch(t, []string{owner.ID}, i.ownersOfApp(t, standaloneOfOther))
}
