package terraform

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"

	currentuserdatasource "github.com/traPtitech/neoshowcase/pkg/infrastructure/terraform/internal/datasource/currentuser"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/terraform/internal/datasource/lookup"
	systeminfodatasource "github.com/traPtitech/neoshowcase/pkg/infrastructure/terraform/internal/datasource/systeminfo"
	applicationresource "github.com/traPtitech/neoshowcase/pkg/infrastructure/terraform/internal/resource/application"
	repositoryresource "github.com/traPtitech/neoshowcase/pkg/infrastructure/terraform/internal/resource/repository"
	userkeyresource "github.com/traPtitech/neoshowcase/pkg/infrastructure/terraform/internal/resource/userkey"
)

const typeName = "neoshowcase"

var _ provider.Provider = (*neoShowcaseProvider)(nil)

type neoShowcaseProvider struct {
	version string
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &neoShowcaseProvider{version: version}
	}
}

func (p *neoShowcaseProvider) Metadata(_ context.Context, _ provider.MetadataRequest, response *provider.MetadataResponse) {
	response.TypeName = typeName
	response.Version = p.version
}

func (p *neoShowcaseProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		repositoryresource.New,
		userkeyresource.New,
		applicationresource.New,
	}
}

func (p *neoShowcaseProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		currentuserdatasource.New,
		systeminfodatasource.New,
		lookup.User,
		lookup.Repository,
		lookup.RepositoryRefs,
		lookup.Application,
		lookup.Build,
	}
}
