package application

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/terraform/internal/gateway"
)

type environmentClient struct {
	pbconnect.APIServiceClient
	value  string
	writes int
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

func TestEnvironmentVariableBuildInputs(t *testing.T) {
	for _, tc := range []struct {
		name       string
		version    int64
		value      string
		wantWrites int
		wantBuild  bool
	}{
		{"unchanged version ignores configured value", 1, "other", 0, false},
		{"resending same value reuses build", 2, "original", 1, false},
		{"new value needs build", 2, "other", 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &environmentClient{value: "original"}
			r := applicationResource{session: &gateway.Session{Client: client}}
			prior := map[string]environmentVariableModel{"TOKEN": {Version: types.Int64Value(1)}}
			desired := map[string]environmentVariableModel{"TOKEN": {Version: types.Int64Value(tc.version)}}
			config := map[string]environmentVariableModel{"TOKEN": {Value: types.StringValue(tc.value)}}
			needsBuild, err := r.environmentBuildInputsChanged(t.Context(), "app", desired, config, prior)
			if err != nil {
				t.Fatal(err)
			}
			if needsBuild != tc.wantBuild {
				t.Errorf("needs build = %v, want %v", needsBuild, tc.wantBuild)
			}
			var diagnostics diag.Diagnostics
			r.reconcileEnvironmentVariables(t.Context(), "app", desired, config, prior, &diagnostics)
			if diagnostics.HasError() {
				t.Fatal(diagnostics)
			}
			if client.writes != tc.wantWrites || (tc.wantWrites > 0 && client.value != tc.value) {
				t.Errorf("expected %d writes of configured value, got %d writes", tc.wantWrites, client.writes)
			}
		})
	}
}
