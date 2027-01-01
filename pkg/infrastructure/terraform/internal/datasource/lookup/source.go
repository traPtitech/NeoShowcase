package lookup

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/terraform/internal/gateway"
)

type source struct {
	name   string
	key    string
	schema schema.Schema
	client pbconnect.APIServiceClient
	lookup func(context.Context, pbconnect.APIServiceClient, string) (any, error)
}

var _ datasource.DataSourceWithConfigure = (*source)(nil)

func (s *source) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + s.name
}

func (s *source) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = s.schema
}

func (s *source) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	session, ok := req.ProviderData.(*gateway.Session)
	if !ok || session == nil {
		resp.Diagnostics.AddError("Unexpected data source configuration", "Expected a NeoShowcase session.")
		return
	}
	s.client = session.Client
}

func (s *source) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if s.client == nil {
		resp.Diagnostics.AddError("NeoShowcase client is not configured", "Configure the NeoShowcase provider before reading this data source.")
		return
	}
	var key types.String
	p := path.Root(s.key)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, p, &key)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if strings.TrimSpace(key.ValueString()) == "" {
		resp.Diagnostics.AddAttributeError(p, "Missing lookup value", s.key+" must not be blank.")
		return
	}
	result, err := s.lookup(ctx, s.client, key.ValueString())
	if err != nil {
		resp.Diagnostics.AddAttributeError(p, "Unable to read neoshowcase_"+s.name, err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, result)...)
}
