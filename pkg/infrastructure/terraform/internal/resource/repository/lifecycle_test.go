package repository

import (
	"context"
	"slices"
	"testing"

	"connectrpc.com/connect/v2"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/terraform/internal/gateway"
)

type repositoryClient struct {
	pbconnect.APIServiceClient
	existing                      *pb.Repository
	listErr, createErr, updateErr error
	created                       *pb.CreateRepositoryRequest
	updated                       *pb.UpdateRepositoryRequest
}

func (c *repositoryClient) GetRepositories(_ context.Context, req *pb.GetRepositoriesRequest) (*pb.GetRepositoriesResponse, error) {
	if req.GetScope() != pb.GetRepositoriesRequest_MINE {
		return nil, connect.NewError(connect.CodePermissionDenied, "expected owned repositories")
	}
	list := &pb.GetRepositoriesResponse{}
	if c.existing != nil {
		list.Repositories = []*pb.Repository{c.existing}
	}
	return list, c.listErr
}

func (c *repositoryClient) CreateRepository(_ context.Context, req *pb.CreateRepositoryRequest) (*pb.Repository, error) {
	c.created = req
	if c.createErr != nil {
		// Another owner may have registered the URL concurrently.
		c.existing = &pb.Repository{Id: "concurrent", Url: req.Url, OwnerIds: []string{"me"}}
		return nil, c.createErr
	}
	c.existing = &pb.Repository{Id: "created", Name: req.Name, Url: req.Url, OwnerIds: []string{"me"}, AuthMethod: pb.Repository_BASIC}
	return c.existing, nil
}

func (c *repositoryClient) UpdateRepository(_ context.Context, req *pb.UpdateRepositoryRequest) (*emptypb.Empty, error) {
	c.updated = req
	if c.updateErr != nil {
		return nil, c.updateErr
	}
	if req.Name != nil {
		c.existing.Name = req.GetName()
	}
	if req.OwnerIds != nil {
		c.existing.OwnerIds = req.GetOwnerIds().GetOwnerIds()
	}
	return &emptypb.Empty{}, nil
}

func (c *repositoryClient) GetRepository(context.Context, *pb.RepositoryIdRequest) (*pb.Repository, error) {
	return c.existing, nil
}

func repositoryInputs(t *testing.T, version int64, additionalOwners ...string) (tfsdk.Plan, tfsdk.Config) {
	t.Helper()
	auth := authModel{Method: types.StringValue("basic"), Username: types.StringValue("git"), PasswordVersion: types.Int64Value(version)}
	object, diags := types.ObjectValueFrom(t.Context(), authAttributeTypes, auth)
	if diags.HasError() {
		t.Fatal(diags)
	}
	plan := tfsdk.Plan{Schema: resourceSchema()}
	model := resourceModel{
		Name: types.StringValue("desired"), URL: types.StringValue("https://example.com/repo.git"),
		Auth: object, AdditionalOwnerIDs: types.SetValueMust(types.StringType, nil), EffectiveOwnerIDs: types.SetUnknown(types.StringType),
	}
	if diags := plan.Set(t.Context(), model); diags.HasError() {
		t.Fatal(diags)
	}
	if len(additionalOwners) > 0 {
		if d := plan.SetAttribute(t.Context(), path.Root("additional_owner_ids"), additionalOwners); d.HasError() {
			t.Fatal(d)
		}
	}
	cfg := plan
	if diags := cfg.SetAttribute(t.Context(), path.Root("auth").AtName("password_wo"), "new password"); diags.HasError() {
		t.Fatal(diags)
	}
	return plan, tfsdk.Config(cfg)
}

func TestRepositoryCreateAdoption(t *testing.T) {
	unavailable := connect.NewError(connect.CodeUnavailable, "unavailable")
	invalid := connect.NewError(connect.CodeInvalidArgument, "invalid credentials")
	for _, tc := range []struct {
		name                          string
		existing                      bool
		listErr, createErr, updateErr error
		wantCreate, wantUpdate        bool
		wantID                        string
	}{
		{name: "new", wantCreate: true, wantID: "created"},
		{name: "owned URL", existing: true, wantUpdate: true, wantID: "existing"},
		{name: "lookup failed", listErr: unavailable},
		{name: "invalid credentials on create", createErr: invalid, wantCreate: true},
		{name: "transient creation failure", createErr: unavailable, wantCreate: true},
		{name: "invalid credentials on adoption", existing: true, updateErr: invalid, wantUpdate: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &repositoryClient{listErr: tc.listErr, createErr: tc.createErr, updateErr: tc.updateErr}
			if tc.existing {
				client.existing = &pb.Repository{Id: "existing", Name: "original", Url: "https://example.com/repo.git", OwnerIds: []string{"me", "other"}, AuthMethod: pb.Repository_BASIC}
			}
			r := repositoryResource{session: &gateway.Session{Client: client, CurrentUser: &pb.User{Id: "me"}}}
			plan, cfg := repositoryInputs(t, 1)
			resp := resource.CreateResponse{State: tfsdk.State{Schema: plan.Schema}}
			r.Create(t.Context(), resource.CreateRequest{Plan: plan, Config: cfg}, &resp)
			if (client.created != nil) != tc.wantCreate || (client.updated != nil) != tc.wantUpdate {
				t.Fatalf("called create=%t, update=%t", client.created != nil, client.updated != nil)
			}
			if tc.wantID == "" {
				if !resp.Diagnostics.HasError() || !resp.State.Raw.IsNull() {
					t.Fatal("failed operation must report an error without taking ownership")
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			var state resourceModel
			if d := resp.State.Get(t.Context(), &state); d.HasError() {
				t.Fatal(d)
			}
			if state.ID.ValueString() != tc.wantID || state.Name.ValueString() != "desired" {
				t.Fatalf("unexpected repository %s %s", state.ID, state.Name)
			}
			if tc.wantUpdate && (client.updated.Id != tc.wantID || !slices.Equal(client.updated.GetOwnerIds().GetOwnerIds(), []string{"me"}) || client.updated.GetAuth().GetBasic().GetPassword() != "new password") {
				t.Fatal("adoption must reconcile credentials and owners")
			}
		})
	}
}

func TestRepositoryOwnerSyncAfterCreation(t *testing.T) {
	for _, tc := range []struct {
		name       string
		updateErr  error
		wantOwners []string
	}{
		{"sync succeeds", nil, []string{"me", "other"}},
		{"sync fails but created ID is retained", connect.NewError(connect.CodeUnavailable, "unavailable"), []string{"me"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &repositoryClient{updateErr: tc.updateErr}
			r := repositoryResource{session: &gateway.Session{Client: client, CurrentUser: &pb.User{Id: "me"}}}
			plan, cfg := repositoryInputs(t, 1, "other")
			resp := resource.CreateResponse{State: tfsdk.State{Schema: plan.Schema}}
			r.Create(t.Context(), resource.CreateRequest{Plan: plan, Config: cfg}, &resp)
			if resp.Diagnostics.HasError() != (tc.updateErr != nil) {
				t.Fatalf("unexpected owner sync diagnostics: %v", resp.Diagnostics)
			}
			if client.updated.GetId() != "created" || !slices.Equal(client.updated.GetOwnerIds().GetOwnerIds(), []string{"me", "other"}) {
				t.Fatal("expected owner sync on the newly created repository")
			}
			if resp.State.Raw.IsNull() {
				t.Fatal("owner sync must preserve the created repository in state")
			}
			var state resourceModel
			if d := resp.State.Get(t.Context(), &state); d.HasError() {
				t.Fatal(d)
			}
			owners, d := stringsFromSet(t.Context(), state.EffectiveOwnerIDs)
			if d.HasError() || state.ID.ValueString() != "created" || !slices.Equal(owners, tc.wantOwners) {
				t.Fatalf("state ID = %s, owners = %v, want created and %v", state.ID, owners, tc.wantOwners)
			}
		})
	}
}

func TestRepositoryPasswordRotation(t *testing.T) {
	for _, tc := range []struct {
		name      string
		priorName string
		version   int64
		rename    bool
		rotate    bool
	}{
		{"unchanged", "desired", 1, false, false},
		{"rename only", "original", 1, true, false},
		{"password only", "desired", 2, false, true},
		{"rename and password", "original", 2, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &repositoryClient{existing: &pb.Repository{Id: "existing", Name: tc.priorName, Url: "https://example.com/repo.git", OwnerIds: []string{"me"}, AuthMethod: pb.Repository_BASIC}}
			r := repositoryResource{session: &gateway.Session{Client: client, CurrentUser: &pb.User{Id: "me"}}}
			old, _ := repositoryInputs(t, 1)
			var model resourceModel
			if d := old.Get(t.Context(), &model); d.HasError() {
				t.Fatal(d)
			}
			prior, d := flattenRepository(t.Context(), client.existing, model.Auth, "me")
			if d.HasError() {
				t.Fatal(d)
			}
			state := tfsdk.State{Schema: old.Schema}
			if d := state.Set(t.Context(), prior); d.HasError() {
				t.Fatal(d)
			}
			plan, cfg := repositoryInputs(t, tc.version)
			resp := resource.UpdateResponse{State: tfsdk.State{Schema: state.Schema}}
			r.Update(t.Context(), resource.UpdateRequest{State: state, Plan: plan, Config: cfg}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if (client.updated != nil) != (tc.rename || tc.rotate) {
				t.Fatalf("UpdateRepository called = %t", client.updated != nil)
			}
			if update := client.updated; update != nil {
				if update.Id != "existing" || update.Url != nil || update.OwnerIds != nil {
					t.Fatal("expected only name or authentication changes on the existing repository")
				}
				if (update.Name != nil) != tc.rename || (tc.rename && update.GetName() != "desired") {
					t.Fatalf("unexpected name update: %q", update.GetName())
				}
			}
			if tc.rotate {
				basic := client.updated.GetAuth().GetBasic()
				if basic.GetUsername() != "git" || basic.GetPassword() != "new password" {
					t.Fatal("missing BASIC credentials")
				}
			} else if client.updated.GetAuth() != nil {
				t.Fatal("unexpected credentials with unchanged password version")
			}
			if d := resp.State.Get(t.Context(), &model); d.HasError() {
				t.Fatal(d)
			}
			auth, d := model.auth(t.Context())
			if d.HasError() || !auth.Password.IsNull() || auth.PasswordVersion.ValueInt64() != tc.version {
				t.Fatal("state must retain only password version")
			}
		})
	}
}
