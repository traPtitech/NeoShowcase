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

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/terraform/internal/gateway"
)

func environmentUpdate(t *testing.T, client *applicationClient, value string) resource.UpdateRequest {
	t.Helper()
	ctx := t.Context()
	state := client.existingState(t)
	plan := tfsdk.Plan(state)
	token := path.Root("environment_variables").AtMapKey("TOKEN")
	if d := plan.SetAttribute(ctx, token.AtName("value_wo_version"), int64(1)); d.HasError() {
		t.Fatal(d)
	}
	cfg := plan
	if d := cfg.SetAttribute(ctx, token.AtName("value_wo"), value); d.HasError() {
		t.Fatal(d)
	}
	return resource.UpdateRequest{State: state, Plan: plan, Config: tfsdk.Config(cfg)}
}

func TestApplicationEnvironmentUpdate(t *testing.T) {
	for _, tc := range []struct {
		name, value string
		newBuild    *pb.Build
		writeErr    error
		wantError   string
		wantCalls   []string
	}{
		{name: "write before triggering build and refresh after success", value: "new",
			newBuild:  &pb.Build{Id: "new", Status: pb.BuildStatus_SUCCEEDED},
			wantCalls: []string{"read environment", "builds", "write", "update", "builds", "read app", "read environment"}},
		{name: "same value still written without waiting", value: "original",
			wantCalls: []string{"read environment", "write", "update", "read app", "read environment"}},
		{name: "failed write prevents update", value: "new", writeErr: connect.NewError(connect.CodeUnavailable, "write failed"), wantError: "write failed",
			wantCalls: []string{"read environment", "builds", "write"}},
		{name: "previous success cannot mask new failure", value: "new",
			newBuild: &pb.Build{Id: "new", Status: pb.BuildStatus_FAILED}, wantError: "FAILED",
			wantCalls: []string{"read environment", "builds", "write", "update", "builds"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx := t.Context()
				client := &applicationClient{value: "original", newBuild: tc.newBuild, writeErr: tc.writeErr}
				req := environmentUpdate(t, client, tc.value)
				r := applicationResource{session: &gateway.Session{Client: client, CurrentUser: &pb.User{Id: "me"}}}
				resp := resource.UpdateResponse{State: req.State}
				r.Update(ctx, req, &resp)
				if !slices.Equal(client.calls, tc.wantCalls) {
					t.Errorf("calls = %v, want %v", client.calls, tc.wantCalls)
				}
				if tc.wantError != "" {
					if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), tc.wantError) {
						t.Fatalf("expected %q, got %v", tc.wantError, resp.Diagnostics)
					}
					return
				}
				if resp.Diagnostics.HasError() {
					t.Fatal(resp.Diagnostics)
				}
				var state resourceModel
				if d := resp.State.Get(ctx, &state); d.HasError() {
					t.Fatal(d)
				}
				wantEnv := variables(t, map[string]environmentVariableModel{"TOKEN": {Version: types.Int64Value(1)}})
				if client.value != tc.value || !state.EnvironmentVariables.Equal(wantEnv) {
					t.Fatal("expected the configured value in Gateway and only the planned version in state")
				}
			})
		})
	}
}

func TestShouldWaitForBuild(t *testing.T) {
	config := func(enabled bool, path string) types.Object {
		build := withBuildType(buildTypeRuntimeBuildpack, func(value *buildModel) {
			value.Context = types.StringValue(path)
			if enabled {
				value.AutoShutdownEnabled = types.BoolValue(true)
				value.AutoShutdownStartup = types.StringValue(startupBehaviorLoadingPage)
			}
		})
		object, diagnostics := types.ObjectValueFrom(t.Context(), buildAttributeTypes, build)
		if diagnostics.HasError() {
			t.Fatal(diagnostics)
		}
		return object
	}
	base := resourceModel{Running: types.BoolValue(true), RefName: types.StringValue("main"), Build: config(false, ".")}
	stopped := base
	stopped.Running = types.BoolValue(false)
	restart := stopped
	restart.CurrentBuildID = types.StringValue("existing")
	newRef := base
	newRef.RefName = types.StringValue("release")
	autoShutdown := base
	autoShutdown.Build = config(true, ".")
	newContext := base
	newContext.Build = config(false, "src")
	for _, tc := range []struct {
		name           string
		prior, desired resourceModel
		want           bool
	}{
		{"stopping despite new build inputs", newContext, stopped, false},
		{"first start", stopped, base, true},
		{"restart existing build", restart, base, false},
		{"new git ref", base, newRef, true},
		{"auto shutdown only", base, autoShutdown, false},
		{"new build context", base, newContext, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := applicationResource{session: &gateway.Session{Client: &applicationClient{}}}
			got, err := r.shouldWaitForBuild(t.Context(), tc.desired, tc.prior, nil)
			if err != nil || got != tc.want {
				t.Errorf("wait = %t, %v, want %t", got, err, tc.want)
			}
		})
	}
}

func TestApplicationUpdateTimesOutWithoutNewBuild(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := &applicationClient{value: "original"}
		req := environmentUpdate(t, client, "changed")
		r := applicationResource{session: &gateway.Session{Client: client, CurrentUser: &pb.User{Id: "me"}}}
		resp := resource.UpdateResponse{State: req.State}
		// Keep the test bounded even if the provider stops setting its own deadline.
		ctx, cancel := context.WithTimeout(t.Context(), 11*time.Minute)
		defer cancel()
		start := time.Now()
		r.Update(ctx, req, &resp)
		if elapsed := time.Since(start); elapsed != 10*time.Minute {
			t.Errorf("waited %v, want 10m", elapsed)
		}
		if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), context.DeadlineExceeded.Error()) {
			t.Fatalf("expected a build timeout, got %v", resp.Diagnostics)
		}
	})
}
