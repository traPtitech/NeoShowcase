package repository_test

import (
	"fmt"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository"
	"github.com/traPtitech/neoshowcase/pkg/test/testhelper"
	"github.com/traPtitech/neoshowcase/pkg/util/optional"
)

func TestApplicationRepository_BulkUpdateState(t *testing.T) {
	db := testhelper.OpenDB(t)
	t.Cleanup(func() { _ = db.Close() })
	ctx := t.Context()
	appRepo := repository.NewApplicationRepository(db)

	owner, err := repository.NewUserRepository(db).EnsureUser(ctx, "owner")
	require.NoError(t, err)
	repo := domain.NewRepository("repo", "https://example.com/repo", optional.None[domain.RepositoryAuth](), []string{owner.ID})
	require.NoError(t, repository.NewGitRepositoryRepository(db).CreateRepository(ctx, repo))

	getApps := func(t *testing.T) map[string]*domain.Application {
		t.Helper()
		apps, err := appRepo.GetApplications(ctx, domain.GetApplicationCondition{})
		require.NoError(t, err)
		return lo.KeyBy(apps, func(app *domain.Application) string { return app.ID })
	}

	newApp := func(t *testing.T, name string) string {
		t.Helper()
		app := &domain.Application{
			ID:               domain.NewID(),
			Name:             name,
			RepositoryID:     repo.ID,
			RefName:          "main",
			Commit:           domain.EmptyCommit,
			DeployType:       domain.DeployTypeRuntime,
			Container:        domain.ContainerStateStarting,
			ContainerMessage: "before",
			Config: domain.ApplicationConfig{
				BuildConfig: &domain.BuildConfigRuntimeBuildpack{Context: "."},
			},
			OwnerIDs: []string{owner.ID},
		}
		require.NoError(t, appRepo.CreateApplication(ctx, app, nil))
		return app.ID
	}
	newApp(t, "not-updated")

	t.Run("no states change nothing", func(t *testing.T) {
		before := getApps(t)
		require.NoError(t, appRepo.BulkUpdateState(ctx, nil))
		require.Equal(t, before, getApps(t))
	})

	t.Run("only the state and message of the given existing apps change", func(t *testing.T) {
		// Most IDs have no app, as if it was deleted during the sync. The apps that exist are around the boundaries of
		// the statements, which update 500 apps each.
		states := make([]*domain.Container, 1001)
		for i := range states {
			states[i] = &domain.Container{ApplicationID: domain.NewID(), State: domain.ContainerStateRunning}
		}
		for i, state := range map[int]domain.ContainerState{
			0:    domain.ContainerStateMissing,
			1:    domain.ContainerStateRunning,
			499:  domain.ContainerStateErrored,
			500:  domain.ContainerStateExited,
			999:  domain.ContainerStateRestarting,
			1000: domain.ContainerStateUnknown,
		} {
			states[i] = &domain.Container{
				ApplicationID: newApp(t, fmt.Sprintf("app-%d", i)),
				State:         state,
				Message:       fmt.Sprintf(`%d: it's "broken"? 壊れた`, i),
			}
		}

		want := getApps(t)
		require.Len(t, want, 7)
		for _, state := range states {
			if app, ok := want[state.ApplicationID]; ok {
				app.Container = state.State
				app.ContainerMessage = state.Message
			}
		}

		require.NoError(t, appRepo.BulkUpdateState(ctx, states))
		require.Equal(t, want, getApps(t))
	})
}
