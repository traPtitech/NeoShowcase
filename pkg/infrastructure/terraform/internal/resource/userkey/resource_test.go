package userkey

import (
	"context"
	"testing"

	"connectrpc.com/connect/v2"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/terraform/internal/gateway"
)

const publicKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIALWIALnhPWigJA3njldxcM91PEkQQN231Ow7czCg8zD laptop"

type keyClient struct {
	pbconnect.APIServiceClient
	keys      []*pb.UserKey
	err       error
	deletedID string
}

func (c *keyClient) GetUserKeys(context.Context, *emptypb.Empty) (*pb.GetUserKeysResponse, error) {
	return &pb.GetUserKeysResponse{Keys: c.keys}, c.err
}

func (c *keyClient) DeleteUserKey(_ context.Context, req *pb.DeleteUserKeyRequest) (*emptypb.Empty, error) {
	c.deletedID = req.GetKeyId()
	return &emptypb.Empty{}, c.err
}

func setup(t *testing.T, client *keyClient) (*userKeyResource, tfsdk.State) {
	t.Helper()
	r := &userKeyResource{session: &gateway.Session{Client: client, CurrentUser: &pb.User{Id: "owner"}}}
	var schema resource.SchemaResponse
	r.Schema(t.Context(), resource.SchemaRequest{}, &schema)
	return r, tfsdk.State{Schema: schema.Schema}
}

func TestImportAndReadUserKey(t *testing.T) {
	ctx := t.Context()
	client := &keyClient{keys: []*pb.UserKey{
		{Id: "another", Name: "laptop", UserId: "owner"},
		{Id: "wanted", Name: "laptop", UserId: "owner", PublicKey: publicKey, CreatedAt: &timestamppb.Timestamp{Seconds: 1}},
	}}
	r, state := setup(t, client)
	if d := state.Set(ctx, resourceModel{}); d.HasError() {
		t.Fatal(d)
	}
	imported := resource.ImportStateResponse{State: state}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "wanted"}, &imported)
	if imported.Diagnostics.HasError() {
		t.Fatal(imported.Diagnostics)
	}
	read := resource.ReadResponse{State: imported.State}
	r.Read(ctx, resource.ReadRequest{State: imported.State}, &read)
	if read.Diagnostics.HasError() {
		t.Fatal(read.Diagnostics)
	}
	var got resourceModel
	if d := read.State.Get(ctx, &got); d.HasError() {
		t.Fatal(d)
	}
	if got.ID.ValueString() != "wanted" || got.PublicKey.ValueString() != publicKey || got.UserID.ValueString() != "owner" || got.Name.ValueString() != "laptop" || got.CreatedAt.ValueString() != "1970-01-01T00:00:01Z" {
		t.Fatalf("unexpected imported key: %+v", got)
	}
}

func TestReadUserKeyOnlyForgetsConfirmedAbsence(t *testing.T) {
	for _, tt := range []struct {
		name, owner string
		err         error
		wantError   bool
	}{
		{"deleted externally", "owner", nil, false},
		{"different session", "another", nil, true},
		{"listing failed", "owner", connect.NewError(connect.CodeUnavailable, "unavailable"), true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			r, state := setup(t, &keyClient{err: tt.err})
			if d := state.Set(ctx, resourceModel{ID: types.StringValue("key"), UserID: types.StringValue(tt.owner)}); d.HasError() {
				t.Fatal(d)
			}
			resp := resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, &resp)
			if resp.Diagnostics.HasError() != tt.wantError || resp.State.Raw.IsNull() == tt.wantError {
				t.Fatalf("diagnostics: %v, state removed: %t", resp.Diagnostics, resp.State.Raw.IsNull())
			}
		})
	}
}

func TestDeleteUserKey(t *testing.T) {
	for _, tt := range []struct {
		name, owner string
		err         error
		wantID      string
		wantError   bool
	}{
		{"already absent", "owner", connect.NewError(connect.CodeNotFound, "gone"), "key", false},
		{"different session", "another", nil, "", true},
		{"delete failed", "owner", connect.NewError(connect.CodeUnavailable, "unavailable"), "key", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			client := &keyClient{err: tt.err}
			r, state := setup(t, client)
			if d := state.Set(ctx, resourceModel{ID: types.StringValue("key"), UserID: types.StringValue(tt.owner)}); d.HasError() {
				t.Fatal(d)
			}
			var resp resource.DeleteResponse
			r.Delete(ctx, resource.DeleteRequest{State: state}, &resp)
			if resp.Diagnostics.HasError() != tt.wantError || client.deletedID != tt.wantID {
				t.Fatalf("diagnostics: %v, delete key ID: %q", resp.Diagnostics, client.deletedID)
			}
		})
	}
}

func TestValidatePublicKey(t *testing.T) {
	for _, tt := range []struct {
		name      string
		key       types.String
		wantError bool
	}{
		{"valid", types.StringValue(publicKey), false},
		{"invalid", types.StringValue("ssh-ed25519 not-a-key"), true},
		{"known at apply", types.StringUnknown(), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			r, state := setup(t, &keyClient{})
			if d := state.Set(ctx, resourceModel{PublicKey: tt.key}); d.HasError() {
				t.Fatal(d)
			}
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config(state)}, &resp)
			if resp.Diagnostics.HasError() != tt.wantError {
				t.Fatalf("diagnostics: %v, want error: %t", resp.Diagnostics, tt.wantError)
			}
		})
	}
}
