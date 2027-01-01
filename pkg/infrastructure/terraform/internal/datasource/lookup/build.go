package lookup

import (
	"context"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
)

type build struct {
	ID            string       `tfsdk:"id"`
	ApplicationID string       `tfsdk:"application_id"`
	Commit        string       `tfsdk:"commit"`
	Status        string       `tfsdk:"status"`
	Retriable     bool         `tfsdk:"retriable"`
	QueuedAt      types.String `tfsdk:"queued_at"`
	StartedAt     types.String `tfsdk:"started_at"`
	UpdatedAt     types.String `tfsdk:"updated_at"`
	FinishedAt    types.String `tfsdk:"finished_at"`
}

func Build() datasource.DataSource {
	return &source{name: "build", key: "id", lookup: readBuild, schema: schema.Schema{
		MarkdownDescription: "Read the status and timestamps of a NeoShowcase build by ID.",
		Attributes: map[string]schema.Attribute{
			"id":             schema.StringAttribute{Required: true},
			"application_id": schema.StringAttribute{Computed: true},
			"commit":         schema.StringAttribute{Computed: true},
			"status":         schema.StringAttribute{Computed: true},
			"retriable":      schema.BoolAttribute{Computed: true},
			"queued_at":      schema.StringAttribute{Computed: true},
			"started_at":     schema.StringAttribute{Computed: true},
			"updated_at":     schema.StringAttribute{Computed: true},
			"finished_at":    schema.StringAttribute{Computed: true},
		},
	}}
}

func readBuild(ctx context.Context, client pbconnect.APIServiceClient, id string) (any, error) {
	b, err := client.GetBuild(ctx, &pb.BuildIdRequest{BuildId: id})
	if err != nil {
		return nil, err
	}
	return build{
		ID: b.GetId(), ApplicationID: b.GetApplicationId(), Commit: b.GetCommit(),
		Status: strings.ToLower(b.GetStatus().String()), Retriable: b.GetRetriable(),
		QueuedAt: timestamp(b.GetQueuedAt()), StartedAt: optionalTime(b.GetStartedAt()),
		UpdatedAt: optionalTime(b.GetUpdatedAt()), FinishedAt: optionalTime(b.GetFinishedAt()),
	}, nil
}

func optionalTime(value *pb.NullTimestamp) types.String {
	if !value.GetValid() {
		return types.StringNull()
	}
	return timestamp(value.GetTimestamp())
}

func timestamp(value *timestamppb.Timestamp) types.String {
	if !value.IsValid() {
		return types.StringNull()
	}
	return types.StringValue(value.AsTime().UTC().Format(time.RFC3339Nano))
}
