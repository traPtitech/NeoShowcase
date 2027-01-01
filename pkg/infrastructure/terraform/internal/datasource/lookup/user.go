package lookup

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/samber/oops"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
)

type user struct {
	Name      string `tfsdk:"name"`
	ID        string `tfsdk:"id"`
	Admin     bool   `tfsdk:"admin"`
	AvatarURL string `tfsdk:"avatar_url"`
}

func User() datasource.DataSource {
	return &source{name: "user", key: "name", lookup: readUser, schema: schema.Schema{
		MarkdownDescription: "Find a NeoShowcase user by exact name.",
		Attributes: map[string]schema.Attribute{
			"name":       schema.StringAttribute{Required: true},
			"id":         schema.StringAttribute{Computed: true},
			"admin":      schema.BoolAttribute{Computed: true},
			"avatar_url": schema.StringAttribute{Computed: true},
		},
	}}
}

func readUser(ctx context.Context, client pbconnect.APIServiceClient, name string) (any, error) {
	response, err := client.GetUsers(ctx, &emptypb.Empty{})
	if err != nil {
		return nil, err
	}
	var match *pb.User
	for _, candidate := range response.GetUsers() {
		if candidate.GetName() != name {
			continue
		}
		if match != nil {
			return nil, oops.Errorf("multiple NeoShowcase users have the name %q", name)
		}
		match = candidate
	}
	if match == nil {
		return nil, oops.Errorf("no NeoShowcase user named %q", name)
	}
	return user{Name: name, ID: match.GetId(), Admin: match.GetAdmin(), AvatarURL: match.GetAvatarUrl()}, nil
}
