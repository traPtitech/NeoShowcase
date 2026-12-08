package repository_test

import (
	"database/sql"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository"
	"github.com/traPtitech/neoshowcase/pkg/test/testhelper"
	"github.com/traPtitech/neoshowcase/pkg/util/optional"
)

type appRepoTestEnv struct {
	t         *testing.T
	db        *sql.DB
	appRepo   domain.ApplicationRepository
	groupRepo domain.ApplicationGroupRepository
	userRepo  domain.UserRepository
	repoID    string
}

func newAppRepoTestEnv(t *testing.T) *appRepoTestEnv {
	t.Helper()
	db := testhelper.OpenDB(t)
	e := &appRepoTestEnv{
		t:         t,
		db:        db,
		appRepo:   repository.NewApplicationRepository(db),
		groupRepo: repository.NewApplicationGroupRepository(db),
		userRepo:  repository.NewUserRepository(db),
	}
	owner := e.newUser("repo-owner")
	repo := domain.NewRepository("repo", "https://example.com/repo", optional.None[domain.RepositoryAuth](), []string{owner})
	require.NoError(t, repository.NewGitRepositoryRepository(db).CreateRepository(t.Context(), repo))
	e.repoID = repo.ID
	return e
}

func (e *appRepoTestEnv) newUser(name string) string {
	e.t.Helper()
	user, err := e.userRepo.EnsureUser(e.t.Context(), name)
	require.NoError(e.t, err)
	return user.ID
}

func (e *appRepoTestEnv) newGroup(ownerIDs ...string) *domain.ApplicationGroup {
	e.t.Helper()
	group := domain.NewApplicationGroup("service", ownerIDs)
	require.NoError(e.t, e.groupRepo.CreateApplicationGroup(e.t.Context(), group))
	return group
}

func (e *appRepoTestEnv) appOf() *domain.Application {
	return &domain.Application{
		ID:           domain.NewID(),
		Name:         "app",
		RepositoryID: e.repoID,
		RefName:      "main",
		Commit:       domain.EmptyCommit,
		DeployType:   domain.DeployTypeRuntime,
		Container:    domain.ContainerStateMissing,
		Config: domain.ApplicationConfig{
			BuildConfig: &domain.BuildConfigRuntimeBuildpack{Context: "."},
		},
	}
}

func (e *appRepoTestEnv) newStandaloneApp(ownerIDs ...string) *domain.Application {
	e.t.Helper()
	app := e.appOf()
	app.OwnerIDs = ownerIDs
	require.NoError(e.t, e.appRepo.CreateApplication(e.t.Context(), app, nil))
	return app
}

func (e *appRepoTestEnv) newAppInGroup(group *domain.ApplicationGroup) *domain.Application {
	e.t.Helper()
	app := e.appOf()
	app.JoinGroup(group.ID)
	require.NoError(e.t, e.appRepo.CreateApplication(e.t.Context(), app, nil))
	return app
}

func (e *appRepoTestEnv) getApp(id string) *domain.Application {
	e.t.Helper()
	app, err := e.appRepo.GetApplication(e.t.Context(), id)
	require.NoError(e.t, err)
	return app
}

func assertErrorType(t *testing.T, want domain.ErrorType, err error) {
	t.Helper()
	require.Error(t, err)
	_, typ, _ := domain.DecomposeError(err)
	assert.Equal(t, want, typ, "error: %v", err)
}

// The condition of the applications a user owns is written in SQL apart from ApplicationOwnership,
// so the two have to agree.
func TestApplicationRepository_GetApplicationsOfUserAgreesWithOwnership(t *testing.T) {
	t.Parallel()
	e := newAppRepoTestEnv(t)
	ctx := t.Context()
	alice, bob := e.newUser("alice"), e.newUser("bob")

	aliceGroup := e.newGroup(alice)
	sharedGroup := e.newGroup(alice, bob)
	bobGroup := e.newGroup(bob)
	apps := []*domain.Application{
		e.newStandaloneApp(alice),
		e.newStandaloneApp(bob),
		e.newStandaloneApp(alice, bob),
		e.newAppInGroup(aliceGroup),
		e.newAppInGroup(sharedGroup),
		e.newAppInGroup(bobGroup),
	}
	// An app that has left alice's group to be owned by bob alone.
	moved := e.newAppInGroup(aliceGroup)
	moved.LeaveGroup([]string{bob})
	require.NoError(t, e.appRepo.SetApplicationGroup(ctx, moved, optional.From(aliceGroup.ID)))
	apps = append(apps, moved)

	appIDs := lo.Map(apps, func(app *domain.Application, _ int) string { return app.ID })
	stored, err := e.appRepo.GetApplications(ctx, domain.GetApplicationCondition{IDIn: optional.From(appIDs)})
	require.NoError(t, err)
	ownerships, err := domain.GetApplicationOwnerships(ctx, e.groupRepo, stored)
	require.NoError(t, err)

	for _, userID := range []string{alice, bob} {
		user := &domain.User{ID: userID}
		var want []string
		for i, app := range stored {
			if ownerships[i].IsOwner(user) {
				want = append(want, app.ID)
			}
		}
		got, err := e.appRepo.GetApplications(ctx, domain.GetApplicationCondition{UserID: optional.From(userID)})
		require.NoError(t, err)
		assert.ElementsMatch(t, want, lo.Map(got, func(app *domain.Application, _ int) string { return app.ID }), "user %s", userID)
	}
}

func TestApplicationRepository_UpdateOwnersOfAppInGroupIsRefused(t *testing.T) {
	t.Parallel()
	e := newAppRepoTestEnv(t)
	alice := e.newUser("alice")
	app := e.newAppInGroup(e.newGroup(alice))

	err := e.appRepo.UpdateApplication(t.Context(), app.ID, &domain.UpdateApplicationArgs{
		Name:     optional.From("renamed"),
		OwnerIDs: optional.From([]string{alice}),
	})
	assertErrorType(t, domain.ErrorTypeFailedPrecondition, err)

	got := e.getApp(app.ID)
	assert.Equal(t, "app", got.Name)
	assert.Empty(t, got.OwnerIDs)
}

func TestApplicationRepository_SetApplicationGroup(t *testing.T) {
	t.Parallel()
	e := newAppRepoTestEnv(t)
	ctx := t.Context()
	alice, bob := e.newUser("alice"), e.newUser("bob")
	group := e.newGroup(bob)
	app := e.newStandaloneApp(alice)

	app.JoinGroup(group.ID)
	require.NoError(t, e.appRepo.SetApplicationGroup(ctx, app, optional.None[string]()))
	got := e.getApp(app.ID)
	assert.Equal(t, optional.From(group.ID), got.GroupID)
	assert.Empty(t, got.OwnerIDs, "the app drops its own owners when it joins a group")

	app.LeaveGroup([]string{alice, bob})
	require.NoError(t, e.appRepo.SetApplicationGroup(ctx, app, optional.From(group.ID)))
	got = e.getApp(app.ID)
	assert.False(t, got.GroupID.Valid)
	assert.ElementsMatch(t, []string{alice, bob}, got.OwnerIDs)

	require.NoError(t, e.appRepo.DeleteApplication(ctx, app.ID))
}

// The usecase checks the group of an app before it calls the repository, and the app can move in between.
func TestApplicationRepository_SetApplicationGroupFailsWhenTheAppHasMoved(t *testing.T) {
	t.Parallel()
	e := newAppRepoTestEnv(t)
	ctx := t.Context()
	alice := e.newUser("alice")
	group := e.newGroup(alice)
	app := e.newStandaloneApp(alice)

	moved := *app
	moved.JoinGroup(group.ID)
	require.NoError(t, e.appRepo.SetApplicationGroup(ctx, &moved, optional.None[string]()))

	other := e.newGroup(alice)
	stale := *app
	stale.JoinGroup(other.ID)
	err := e.appRepo.SetApplicationGroup(ctx, &stale, optional.None[string]())
	assertErrorType(t, domain.ErrorTypeFailedPrecondition, err)
	assert.Equal(t, optional.From(group.ID), e.getApp(app.ID).GroupID)
}
