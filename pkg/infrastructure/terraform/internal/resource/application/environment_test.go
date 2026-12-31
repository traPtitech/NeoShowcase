package application

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/terraform/internal/gateway"
)

type environmentClient struct {
	pbconnect.APIServiceClient
	app                       *pb.Application
	updated                   bool
	buildStatus               pb.BuildStatus
	buildsBefore, buildsAfter int
	value                     string
	writes                    int
}

func (c *environmentClient) GetEnvVars(context.Context, *pb.ApplicationIdRequest) (*pb.ApplicationEnvVars, error) {
	return &pb.ApplicationEnvVars{Variables: []*pb.ApplicationEnvVar{
		{Key: "TOKEN", Value: c.value},
		{Key: "NS_SYSTEM", System: true, Value: "managed"},
	}}, nil
}

func (c *environmentClient) SetEnvVar(_ context.Context, req *pb.SetApplicationEnvVarRequest) (*emptypb.Empty, error) {
	c.writes++
	c.value = req.GetValue()
	return &emptypb.Empty{}, nil
}

func (c *environmentClient) GetApplication(context.Context, *pb.ApplicationIdRequest) (*pb.Application, error) {
	return c.app, nil
}

func (c *environmentClient) UpdateApplication(_ context.Context, req *pb.UpdateApplicationRequest) (*emptypb.Empty, error) {
	c.updated = true
	if req.Config != nil {
		c.app.Config = req.Config
	}
	return &emptypb.Empty{}, nil
}

func (c *environmentClient) GetBuilds(context.Context, *pb.ApplicationIdRequest) (*pb.GetBuildsResponse, error) {
	builds := []*pb.Build{{Id: "previous", Status: pb.BuildStatus_SUCCEEDED}}
	if c.updated {
		c.buildsAfter++
		builds = append(builds, &pb.Build{Id: "new", Status: c.buildStatus})
	} else {
		c.buildsBefore++
	}
	return &pb.GetBuildsResponse{Builds: builds}, nil
}

func applicationUpdate(t *testing.T, client *environmentClient, tc updateCase) resource.UpdateRequest {
	t.Helper()
	ctx := t.Context()
	env, err := client.GetEnvVars(ctx, &pb.ApplicationIdRequest{Id: client.app.Id})
	if err != nil {
		t.Fatal(err)
	}
	prior, diags := flattenApplication(ctx, client.app, env.Variables, types.MapNull(types.ObjectType{AttrTypes: environmentVariableAttributeTypes}), "me")
	if diags.HasError() {
		t.Fatal(diags)
	}
	state := tfsdk.State{Schema: resourceSchema()}
	if d := state.Set(ctx, prior); d.HasError() {
		t.Fatal(d)
	}
	plan := tfsdk.Plan(state)
	token := path.Root("environment_variables").AtMapKey("TOKEN")
	if d := plan.SetAttribute(ctx, token.AtName("value_wo_version"), tc.version); d.HasError() {
		t.Fatal(d)
	}
	if tc.autoShutdown || tc.buildContext != "" {
		build := withBuildType(buildTypeRuntimeBuildpack, func(b *buildModel) {
			b.Context = types.StringValue(tc.buildContext)
			if tc.autoShutdown {
				b.AutoShutdownEnabled = types.BoolValue(true)
				b.AutoShutdownStartup = types.StringValue(startupBehaviorBlocking)
			}
		})
		if d := plan.SetAttribute(ctx, path.Root("build"), build); d.HasError() {
			t.Fatal(d)
		}
	}
	cfg := plan
	if d := cfg.SetAttribute(ctx, token.AtName("value_wo"), tc.value); d.HasError() {
		t.Fatal(d)
	}
	return resource.UpdateRequest{State: state, Plan: plan, Config: tfsdk.Config(cfg)}
}

type updateCase struct {
	name         string
	stopped      bool
	version      int64
	value        string
	buildContext string
	autoShutdown bool
	wantWrites   int
	wantBuild    bool
	failBuild    bool
}

func TestApplicationUpdateBuildWait(t *testing.T) {
	for _, tc := range []updateCase{
		{name: "unchanged version ignores configured value", value: "other"},
		{name: "stopped application", stopped: true, version: 1, value: "other", wantWrites: 1},
		{name: "resending same value reuses build", version: 1, value: "original", wantWrites: 1},
		{name: "new value needs build", version: 1, value: "other", wantWrites: 1, wantBuild: true},
		{name: "auto shutdown only", autoShutdown: true, value: "original"},
		{name: "new build context", buildContext: "src", value: "original", wantBuild: true},
		{name: "previous success cannot mask new failure", buildContext: "src", value: "original", wantBuild: true, failBuild: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			client := &environmentClient{value: "original", buildStatus: pb.BuildStatus_SUCCEEDED, app: &pb.Application{
				Id: "app", Name: "app", RepositoryId: "repo", RefName: "main", Running: !tc.stopped, OwnerIds: []string{"me"},
				Config: &pb.ApplicationConfig{BuildConfig: &pb.ApplicationConfig_RuntimeBuildpack{RuntimeBuildpack: &pb.BuildConfigRuntimeBuildpack{RuntimeConfig: &pb.RuntimeConfig{}}}},
			}}
			if tc.failBuild {
				client.buildStatus = pb.BuildStatus_FAILED
			}
			req := applicationUpdate(t, client, tc)
			r := applicationResource{session: &gateway.Session{Client: client, CurrentUser: &pb.User{Id: "me"}}}
			resp := resource.UpdateResponse{State: req.State}
			r.Update(ctx, req, &resp)
			if ctx.Err() != nil {
				t.Fatal(ctx.Err())
			}
			if resp.Diagnostics.HasError() != tc.failBuild {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if tc.failBuild && !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), "FAILED") {
				t.Fatalf("unexpected build failure: %v", resp.Diagnostics)
			}
			if (client.buildsBefore > 0) != tc.wantBuild || (client.buildsAfter > 0) != tc.wantBuild {
				t.Errorf("GetBuilds before/after update = %d/%d, want wait = %t", client.buildsBefore, client.buildsAfter, tc.wantBuild)
			}
			if client.writes != tc.wantWrites || (tc.wantWrites > 0 && client.value != tc.value) {
				t.Errorf("expected %d writes of configured value, got %d writes", tc.wantWrites, client.writes)
			}
		})
	}
}
