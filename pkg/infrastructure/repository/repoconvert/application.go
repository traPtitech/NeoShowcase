package repoconvert

import (
	"cmp"
	"slices"
	"strings"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository/models"
	"github.com/traPtitech/neoshowcase/pkg/util/ds"
	"github.com/traPtitech/neoshowcase/pkg/util/mapper"
)

var DeployTypeMapper = mapper.MustNewValueMapper(map[string]domain.DeployType{
	models.ApplicationsDeployTypeRuntime: domain.DeployTypeRuntime,
	models.ApplicationsDeployTypeStatic:  domain.DeployTypeStatic,
})

var ContainerStateMapper = mapper.MustNewValueMapper(map[string]domain.ContainerState{
	models.ApplicationsContainerMissing:    domain.ContainerStateMissing,
	models.ApplicationsContainerStarting:   domain.ContainerStateStarting,
	models.ApplicationsContainerRestarting: domain.ContainerStateRestarting,
	models.ApplicationsContainerRunning:    domain.ContainerStateRunning,
	models.ApplicationsContainerExited:     domain.ContainerStateExited,
	models.ApplicationsContainerErrored:    domain.ContainerStateErrored,
	models.ApplicationsContainerUnknown:    domain.ContainerStateUnknown,
})

func FromDomainApplication(app *domain.Application) *models.Application {
	return &models.Application{
		ID:               app.ID,
		Name:             app.Name,
		RepositoryID:     app.RepositoryID,
		RefName:          app.RefName,
		Commit:           app.Commit,
		DeployType:       DeployTypeMapper.FromMust(app.DeployType),
		Running:          app.Running,
		Container:        ContainerStateMapper.FromMust(app.Container),
		ContainerMessage: app.ContainerMessage,
		CurrentBuild:     app.CurrentBuild,
		CreatedAt:        app.CreatedAt,
		UpdatedAt:        app.UpdatedAt,
	}
}

func ToDomainApplication(app *models.Application) *domain.Application {
	return &domain.Application{
		ID:               app.ID,
		Name:             app.Name,
		RepositoryID:     app.RepositoryID,
		RefName:          app.RefName,
		Commit:           app.Commit,
		DeployType:       DeployTypeMapper.IntoMust(app.DeployType),
		Running:          app.Running,
		Container:        ContainerStateMapper.IntoMust(app.Container),
		ContainerMessage: app.ContainerMessage,
		CurrentBuild:     app.CurrentBuild,
		CreatedAt:        app.CreatedAt,
		UpdatedAt:        app.UpdatedAt,

		Config:           ToDomainApplicationConfig(app.R.ApplicationConfig),
		Websites:         toDomainWebsites(app.R.Websites),
		PortPublications: ds.Map(app.R.PortPublications, ToDomainPortPublication),
		OwnerIDs:         ds.Map(app.R.Users, func(user *models.User) string { return user.ID }),
	}
}

// toDomainWebsites orders websites by URL. The IDs change whenever the websites of an application are updated, so that
// the order of the rows in the database (that of the IDs) would appear to be random.
func toDomainWebsites(rows []*models.Website) []*domain.Website {
	websites := ds.Map(rows, ToDomainWebsite)
	slices.SortFunc(websites, func(a, b *domain.Website) int {
		return cmp.Or(
			strings.Compare(a.FQDN, b.FQDN),
			strings.Compare(a.PathPrefix, b.PathPrefix),
			strings.Compare(a.ID, b.ID),
		)
	})
	return websites
}
