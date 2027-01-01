package application

import (
	"context"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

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

type applicationClient struct {
	pbconnect.APIServiceClient
	app            *pb.Application
	value          string
	calls          []string
	writeErr       error
	stopErr        error
	newBuild       *pb.Build
	buildTriggered bool
}

func (c *applicationClient) GetEnvVars(context.Context, *pb.ApplicationIdRequest) (*pb.ApplicationEnvVars, error) {
	c.calls = append(c.calls, "read environment")
	return &pb.ApplicationEnvVars{Variables: []*pb.ApplicationEnvVar{{Key: "TOKEN", Value: c.value}}}, nil
}

func (c *applicationClient) SetEnvVar(_ context.Context, req *pb.SetApplicationEnvVarRequest) (*emptypb.Empty, error) {
	c.calls = append(c.calls, "write")
	if c.writeErr != nil {
		return nil, c.writeErr
	}
	c.value = req.GetValue()
	return &emptypb.Empty{}, nil
}

func (c *applicationClient) UpdateApplication(_ context.Context, _ *pb.UpdateApplicationRequest) (*emptypb.Empty, error) {
	c.calls = append(c.calls, "update")
	c.buildTriggered = true
	return &emptypb.Empty{}, nil
}

func (c *applicationClient) GetBuilds(context.Context, *pb.ApplicationIdRequest) (*pb.GetBuildsResponse, error) {
	c.calls = append(c.calls, "builds")
	var builds []*pb.Build
	if id := c.app.GetCurrentBuild(); id != "" {
		builds = append(builds, &pb.Build{Id: id, Status: pb.BuildStatus_SUCCEEDED})
	}
	if c.newBuild != nil && c.buildTriggered {
		builds = append(builds, c.newBuild)
	}
	return &pb.GetBuildsResponse{Builds: builds}, nil
}

func (c *applicationClient) GetApplication(context.Context, *pb.ApplicationIdRequest) (*pb.Application, error) {
	c.calls = append(c.calls, "read app")
	return c.app, nil
}

func (c *applicationClient) CreateApplication(_ context.Context, req *pb.CreateApplicationRequest) (*pb.Application, error) {
	c.calls = append(c.calls, "create")
	if req.StartOnCreate {
		return nil, connect.NewError(connect.CodeInvalidArgument, "application started before configuration")
	}
	c.app = &pb.Application{Id: "created", Name: req.Name, RepositoryId: req.RepositoryId, RefName: req.RefName, Config: req.Config, OwnerIds: []string{"me"}}
	return c.app, nil
}

func (c *applicationClient) StartApplication(_ context.Context, req *pb.ApplicationIdRequest) (*emptypb.Empty, error) {
	c.calls = append(c.calls, "start")
	if req.Id != c.app.Id || c.value != "initial" {
		return nil, connect.NewError(connect.CodeFailedPrecondition, "application not configured")
	}
	c.app.Running = true
	c.buildTriggered = true
	return &emptypb.Empty{}, nil
}

func (c *applicationClient) GetBuild(_ context.Context, req *pb.BuildIdRequest) (*pb.Build, error) {
	c.calls = append(c.calls, "status")
	if req.BuildId != c.newBuild.GetId() {
		return nil, connect.NewError(connect.CodeNotFound, "unexpected build")
	}
	c.app.CurrentBuild = req.BuildId
	return &pb.Build{Id: req.BuildId, Status: pb.BuildStatus_SUCCEEDED}, nil
}

func runningApplicationRequest(t *testing.T) resource.CreateRequest {
	t.Helper()
	ctx := t.Context()
	build, d := types.ObjectValueFrom(ctx, buildAttributeTypes, withBuildType(buildTypeRuntimeBuildpack, nil))
	if d.HasError() {
		t.Fatal(d)
	}
	plan := tfsdk.Plan{Schema: resourceSchema()}
	model := resourceModel{
		Name: types.StringValue("example"), RepositoryID: types.StringValue("repo"), RefName: types.StringValue("main"),
		Build: build, Running: types.BoolValue(true),
		URLs:               types.SetValueMust(types.ObjectType{AttrTypes: urlAttributeTypes}, nil),
		PortForwardings:    types.SetValueMust(types.ObjectType{AttrTypes: portForwardingAttributeTypes}, nil),
		AdditionalOwnerIDs: types.SetValueMust(types.StringType, nil),
		EffectiveOwnerIDs:  types.SetUnknown(types.StringType), SystemEnvironmentVariableKeys: types.SetUnknown(types.StringType),
		EnvironmentVariables: variables(t, map[string]environmentVariableModel{"TOKEN": {Version: types.Int64Value(1)}}),
	}
	if d := plan.Set(ctx, model); d.HasError() {
		t.Fatal(d)
	}
	config := plan
	if d := config.SetAttribute(ctx, path.Root("environment_variables").AtMapKey("TOKEN").AtName("value_wo"), "initial"); d.HasError() {
		t.Fatal(d)
	}
	return resource.CreateRequest{Config: tfsdk.Config(config), Plan: plan}
}

func TestCreateRunningApplication(t *testing.T) {
	for _, tc := range []struct {
		name        string
		build       *pb.Build
		wantElapsed time.Duration
	}{
		{"configure before start and wait for success", &pb.Build{Id: "first", Status: pb.BuildStatus_QUEUED}, 11 * time.Second},
		{"retain created ID on timeout", nil, 10 * time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				client := &applicationClient{newBuild: tc.build}
				r := applicationResource{session: &gateway.Session{Client: client, CurrentUser: &pb.User{Id: "me"}}}
				req := runningApplicationRequest(t)
				resp := resource.CreateResponse{State: tfsdk.State{Schema: req.Plan.Schema}}
				ctx, cancel := context.WithTimeout(t.Context(), 11*time.Minute)
				defer cancel()
				start := time.Now()
				r.Create(ctx, req, &resp)
				if elapsed := time.Since(start); elapsed != tc.wantElapsed {
					t.Errorf("elapsed = %v, want %v", elapsed, tc.wantElapsed)
				}
				var state resourceModel
				if d := resp.State.Get(ctx, &state); d.HasError() {
					t.Fatal(d)
				}
				if state.ID.ValueString() != "created" {
					t.Fatalf("missing created application ID: %s", state.ID)
				}
				if tc.build == nil {
					if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), context.DeadlineExceeded.Error()) {
						t.Fatalf("expected a timeout, got %v", resp.Diagnostics)
					}
					return
				}
				if resp.Diagnostics.HasError() {
					t.Fatal(resp.Diagnostics)
				}
				want := []string{"create", "write", "builds", "start", "builds", "status", "read app", "read environment"}
				if !slices.Equal(client.calls, want) {
					t.Errorf("calls = %v, want %v", client.calls, want)
				}
				if !state.Running.ValueBool() || state.CurrentBuildID.ValueString() != "first" {
					t.Fatal("state must reflect the running application after its first build")
				}
			})
		})
	}
}

func (c *applicationClient) StopApplication(_ context.Context, req *pb.ApplicationIdRequest) (*emptypb.Empty, error) {
	c.calls = append(c.calls, "stop")
	if req.Id != c.app.Id {
		return nil, connect.NewError(connect.CodeNotFound, "unknown application")
	}
	if c.stopErr != nil {
		return nil, c.stopErr
	}
	c.app.Running = false
	return &emptypb.Empty{}, nil
}

func (c *applicationClient) DeleteApplication(_ context.Context, req *pb.ApplicationIdRequest) (*emptypb.Empty, error) {
	c.calls = append(c.calls, "delete")
	if req.Id != c.app.Id {
		return nil, connect.NewError(connect.CodeNotFound, "unknown application")
	}
	if c.app.Running {
		return nil, connect.NewError(connect.CodeFailedPrecondition, "application still running")
	}
	c.app = nil
	return &emptypb.Empty{}, nil
}

func TestDeleteRunningApplication(t *testing.T) {
	for _, tc := range []struct {
		name      string
		stopErr   error
		wantCalls []string
	}{
		{"stop before deletion", nil, []string{"read app", "stop", "delete"}},
		{"stop failure prevents deletion", connect.NewError(connect.CodeUnavailable, "unavailable"), []string{"read app", "stop"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			client := &applicationClient{stopErr: tc.stopErr}
			r := applicationResource{session: &gateway.Session{Client: client, CurrentUser: &pb.User{Id: "me"}}}
			state := client.existingState(t)
			// The application may have been started outside Terraform since the last refresh.
			if d := state.SetAttribute(ctx, path.Root("running"), false); d.HasError() {
				t.Fatal(d)
			}
			resp := resource.DeleteResponse{State: state}
			r.Delete(ctx, resource.DeleteRequest{State: state}, &resp)
			if !slices.Equal(client.calls, tc.wantCalls) {
				t.Errorf("calls = %v, want %v", client.calls, tc.wantCalls)
			}
			if resp.Diagnostics.HasError() != (tc.stopErr != nil) || (client.app != nil) != (tc.stopErr != nil) {
				t.Fatalf("unexpected delete result: app present = %t, diagnostics = %v", client.app != nil, resp.Diagnostics)
			}
		})
	}
}

func (c *applicationClient) existingState(t *testing.T) tfsdk.State {
	t.Helper()
	ctx := t.Context()
	c.app = &pb.Application{
		Id: "app", CurrentBuild: "previous", Name: "app", RepositoryId: "repo", RefName: "main", Running: true, OwnerIds: []string{"me"},
		Config: &pb.ApplicationConfig{BuildConfig: &pb.ApplicationConfig_RuntimeBuildpack{RuntimeBuildpack: &pb.BuildConfigRuntimeBuildpack{RuntimeConfig: &pb.RuntimeConfig{}}}},
	}
	env := []*pb.ApplicationEnvVar{{Key: "TOKEN", Value: c.value}}
	prior, d := flattenApplication(ctx, c.app, env, types.MapNull(types.ObjectType{AttrTypes: environmentVariableAttributeTypes}), "me")
	if d.HasError() {
		t.Fatal(d)
	}
	state := tfsdk.State{Schema: resourceSchema()}
	if d := state.Set(ctx, prior); d.HasError() {
		t.Fatal(d)
	}
	return state
}
