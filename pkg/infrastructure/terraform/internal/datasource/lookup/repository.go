package lookup

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
)

type repository struct {
	ID         string   `tfsdk:"id"`
	Name       string   `tfsdk:"name"`
	URL        string   `tfsdk:"url"`
	HTMLURL    string   `tfsdk:"html_url"`
	AuthMethod string   `tfsdk:"auth_method"`
	OwnerIDs   []string `tfsdk:"owner_ids"`
}

func Repository() datasource.DataSource {
	return &source{name: "repository", key: "id", lookup: readRepository, schema: schema.Schema{
		MarkdownDescription: "Read an existing NeoShowcase repository by ID.",
		Attributes: map[string]schema.Attribute{
			"id":          schema.StringAttribute{Required: true},
			"name":        schema.StringAttribute{Computed: true},
			"url":         schema.StringAttribute{Computed: true},
			"html_url":    schema.StringAttribute{Computed: true},
			"auth_method": schema.StringAttribute{Computed: true},
			"owner_ids":   schema.SetAttribute{Computed: true, ElementType: types.StringType},
		},
	}}
}

func readRepository(ctx context.Context, client pbconnect.APIServiceClient, id string) (any, error) {
	repo, err := client.GetRepository(ctx, &pb.RepositoryIdRequest{RepositoryId: id})
	if err != nil {
		return nil, err
	}
	return repository{ID: repo.GetId(), Name: repo.GetName(), URL: repo.GetUrl(), HTMLURL: repo.GetHtmlUrl(), AuthMethod: strings.ToLower(repo.GetAuthMethod().String()), OwnerIDs: repo.GetOwnerIds()}, nil
}

type repositoryRefs struct {
	RepositoryID string            `tfsdk:"repository_id"`
	Refs         map[string]string `tfsdk:"refs"`
}

func RepositoryRefs() datasource.DataSource {
	return &source{name: "repository_refs", key: "repository_id", lookup: readRefs, schema: schema.Schema{
		MarkdownDescription: "Resolve Git ref names to commit hashes for a repository.",
		Attributes: map[string]schema.Attribute{
			"repository_id": schema.StringAttribute{Required: true},
			"refs":          schema.MapAttribute{Computed: true, ElementType: types.StringType},
		},
	}}
}

func readRefs(ctx context.Context, client pbconnect.APIServiceClient, id string) (any, error) {
	response, err := client.GetRepositoryRefs(ctx, &pb.RepositoryIdRequest{RepositoryId: id})
	if err != nil {
		return nil, err
	}
	refs := make(map[string]string, len(response.GetRefs()))
	for _, ref := range response.GetRefs() {
		refs[ref.GetRefName()] = ref.GetCommit()
	}
	return repositoryRefs{RepositoryID: id, Refs: refs}, nil
}
