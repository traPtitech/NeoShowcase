package repofetcher

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/util/discovery"
)

type fakeGitRepo struct {
	domain.GitRepositoryRepository
	repos []*domain.Repository
}

func (r *fakeGitRepo) GetRepositories(context.Context, domain.GetRepositoryCondition) ([]*domain.Repository, error) {
	return r.repos, nil
}

type fakeAppRepo struct {
	domain.ApplicationRepository
	apps []*domain.Application
}

func (r *fakeAppRepo) GetApplications(context.Context, domain.GetApplicationCondition) ([]*domain.Application, error) {
	return r.apps, nil
}

func TestDoFetchEpoch_RepositoryAddedWhileListing(t *testing.T) {
	t.Parallel()
	cluster := discovery.NewCluster(discovery.NewSingleDiscoverer("127.0.0.1"))
	go func() { _ = cluster.Start(t.Context()) }()

	// The application is of a repository added after the repositories were listed, but before the applications were.
	r := &service{
		cluster: cluster,
		gitRepo: &fakeGitRepo{},
		appRepo: &fakeAppRepo{apps: []*domain.Application{
			{ID: "app", RepositoryID: "added-repo", Running: true, UpdatedAt: time.Now()},
		}},
	}

	count, err := r.doFetchEpoch(t.Context(), 0)
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}
