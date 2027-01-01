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

type application struct {
	ID                string       `tfsdk:"id"`
	Name              string       `tfsdk:"name"`
	RepositoryID      string       `tfsdk:"repository_id"`
	RefName           string       `tfsdk:"ref_name"`
	Commit            string       `tfsdk:"commit"`
	DeployType        string       `tfsdk:"deploy_type"`
	Running           bool         `tfsdk:"running"`
	ContainerState    string       `tfsdk:"container_state"`
	CurrentBuildID    types.String `tfsdk:"current_build_id"`
	LatestBuildStatus types.String `tfsdk:"latest_build_status"`
	OwnerIDs          []string     `tfsdk:"owner_ids"`
}

func Application() datasource.DataSource {
	return &source{name: "application", key: "id", lookup: readApplication, schema: schema.Schema{
		MarkdownDescription: "Read an application's source, deployment state, and owners by ID.",
		Attributes: map[string]schema.Attribute{
			"id":                  schema.StringAttribute{Required: true},
			"name":                schema.StringAttribute{Computed: true},
			"repository_id":       schema.StringAttribute{Computed: true},
			"ref_name":            schema.StringAttribute{Computed: true},
			"commit":              schema.StringAttribute{Computed: true},
			"deploy_type":         schema.StringAttribute{Computed: true},
			"running":             schema.BoolAttribute{Computed: true},
			"container_state":     schema.StringAttribute{Computed: true},
			"current_build_id":    schema.StringAttribute{Computed: true},
			"latest_build_status": schema.StringAttribute{Computed: true},
			"owner_ids":           schema.SetAttribute{Computed: true, ElementType: types.StringType},
		},
	}}
}

func readApplication(ctx context.Context, client pbconnect.APIServiceClient, id string) (any, error) {
	app, err := client.GetApplication(ctx, &pb.ApplicationIdRequest{Id: id})
	if err != nil {
		return nil, err
	}
	state := application{
		ID: app.GetId(), Name: app.GetName(), RepositoryID: app.GetRepositoryId(), RefName: app.GetRefName(),
		Commit: app.GetCommit(), DeployType: strings.ToLower(app.GetDeployType().String()),
		Running: app.GetRunning(), ContainerState: strings.ToLower(app.GetContainer().String()),
		OwnerIDs: app.GetOwnerIds(),
	}
	if app.GetCurrentBuild() != "" {
		state.CurrentBuildID = types.StringValue(app.GetCurrentBuild())
	}
	if app.LatestBuildStatus != nil {
		state.LatestBuildStatus = types.StringValue(strings.ToLower(app.GetLatestBuildStatus().String()))
	}
	return state, nil
}
