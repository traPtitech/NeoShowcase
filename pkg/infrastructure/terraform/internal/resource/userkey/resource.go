package userkey

import (
	"context"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/terraform/internal/gateway"
)

var (
	_ resource.ResourceWithConfigure      = (*userKeyResource)(nil)
	_ resource.ResourceWithImportState    = (*userKeyResource)(nil)
	_ resource.ResourceWithValidateConfig = (*userKeyResource)(nil)
)

type userKeyResource struct {
	session *gateway.Session
}

type resourceModel struct {
	ID        types.String `tfsdk:"id"`
	UserID    types.String `tfsdk:"user_id"`
	Name      types.String `tfsdk:"name"`
	PublicKey types.String `tfsdk:"public_key"`
	CreatedAt types.String `tfsdk:"created_at"`
}

func New() resource.Resource {
	return &userKeyResource{}
}

func (r *userKeyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user_key"
}

func (r *userKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Registers an SSH public key for the authenticated user's access to application containers.",
		Attributes: map[string]schema.Attribute{
			"id":         schema.StringAttribute{Computed: true, MarkdownDescription: "NeoShowcase user key ID."},
			"user_id":    schema.StringAttribute{Computed: true, MarkdownDescription: "ID of the user who registered the key."},
			"created_at": schema.StringAttribute{Computed: true, MarkdownDescription: "Registration time in RFC 3339 format."},
			"name": schema.StringAttribute{
				Required: true, MarkdownDescription: "Display name of the key. Changes replace the key.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"public_key": schema.StringAttribute{
				Required: true, MarkdownDescription: "SSH public key in OpenSSH authorized_keys format. Changes replace the key.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *userKeyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	session, ok := req.ProviderData.(*gateway.Session)
	if !ok || session == nil || session.Client == nil || session.CurrentUser.GetId() == "" {
		resp.Diagnostics.AddError("Unexpected resource configuration", "Expected an authenticated NeoShowcase session.")
		return
	}
	r.session = session
}

func (r *userKeyResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var key types.String
	p := path.Root("public_key")
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, p, &key)...)
	if resp.Diagnostics.HasError() || key.IsUnknown() || key.IsNull() {
		return
	}
	candidate := domain.UserKey{PublicKey: key.ValueString()}
	if err := candidate.Validate(); err != nil {
		resp.Diagnostics.AddAttributeError(p, "Invalid SSH public key", "Supply an SSH public key in OpenSSH authorized_keys format.")
	}
}

func (r *userKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *userKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() || !r.checkSession(plan.UserID, &resp.Diagnostics) {
		return
	}
	key, err := r.session.Client.CreateUserKey(ctx, &pb.CreateUserKeyRequest{Name: plan.Name.ValueString(), PublicKey: plan.PublicKey.ValueString()})
	if err != nil {
		resp.Diagnostics.AddError("Unable to register SSH public key", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, flatten(key))...)
}

func (r *userKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || !r.checkSession(state.UserID, &resp.Diagnostics) {
		return
	}
	keys, err := r.session.Client.GetUserKeys(ctx, &emptypb.Empty{})
	if err != nil {
		resp.Diagnostics.AddError("Unable to list SSH public keys", err.Error())
		return
	}
	for _, key := range keys.GetKeys() {
		if key.GetId() == state.ID.ValueString() {
			resp.Diagnostics.Append(resp.State.Set(ctx, flatten(key))...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *userKeyResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Cannot update SSH public key", "NeoShowcase requires replacement when the name or public key changes.")
}

func (r *userKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state resourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || !r.checkSession(state.UserID, &resp.Diagnostics) {
		return
	}
	_, err := r.session.Client.DeleteUserKey(ctx, &pb.DeleteUserKeyRequest{KeyId: state.ID.ValueString()})
	if err != nil && !gateway.IsNotFound(err) {
		resp.Diagnostics.AddError("Unable to delete SSH public key", err.Error())
	}
}

// Gateway lists and deletes keys only for the caller. A different account
// would make an existing key appear to have been deleted.
func (r *userKeyResource) checkSession(owner types.String, diagnostics *diag.Diagnostics) bool {
	if r.session == nil {
		diagnostics.AddError("NeoShowcase client is not configured", "Configure the NeoShowcase provider before managing this resource.")
		return false
	}
	if !owner.IsNull() && !owner.IsUnknown() && owner.ValueString() != r.session.CurrentUser.GetId() {
		diagnostics.AddError("SSH public key belongs to another user", "Authenticate as the user who registered the key.")
		return false
	}
	return true
}

func flatten(key *pb.UserKey) resourceModel {
	createdAt := types.StringNull()
	if key.GetCreatedAt().IsValid() {
		createdAt = types.StringValue(key.GetCreatedAt().AsTime().UTC().Format(time.RFC3339Nano))
	}
	return resourceModel{
		ID:        types.StringValue(key.GetId()),
		UserID:    types.StringValue(key.GetUserId()),
		Name:      types.StringValue(key.GetName()),
		PublicKey: types.StringValue(key.GetPublicKey()),
		CreatedAt: createdAt,
	}
}
