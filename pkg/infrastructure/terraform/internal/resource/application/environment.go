package application

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
)

type environmentAction int

const (
	addVariable environmentAction = iota
	updateVariable
	deleteVariable
)

type environmentChange struct {
	key    string
	action environmentAction
	value  string
}

type environmentChanges []environmentChange

// Validate all write-only inputs before the first mutation. Only versions belong in state.
func planEnvironmentChanges(ctx context.Context, plan, config, state types.Map) (environmentChanges, diag.Diagnostics) {
	desired, diagnostics := environmentVariablesFromMap(ctx, plan)
	configured, configDiagnostics := environmentVariablesFromMap(ctx, config)
	prior, stateDiagnostics := environmentVariablesFromMap(ctx, state)
	diagnostics.Append(configDiagnostics...)
	diagnostics.Append(stateDiagnostics...)
	if diagnostics.HasError() {
		return nil, diagnostics
	}

	var changes environmentChanges
	for key := range prior {
		if _, keep := desired[key]; !keep {
			changes = append(changes, environmentChange{key: key, action: deleteVariable})
		}
	}
	for key, variable := range desired {
		action := addVariable
		if previous, exists := prior[key]; exists {
			if variable.Version.Equal(previous.Version) {
				continue
			}
			action = updateVariable
		}
		value := configured[key].Value
		if value.IsNull() || value.IsUnknown() {
			diagnostics.AddAttributeError(path.Root("environment_variables").AtMapKey(key).AtName("value_wo"), "Missing environment variable value", fmt.Sprintf("Set value_wo to create or update environment variable %q.", key))
			continue
		}
		changes = append(changes, environmentChange{key: key, action: action, value: value.ValueString()})
	}
	if diagnostics.HasError() {
		return nil, diagnostics
	}
	slices.SortFunc(changes, func(a, b environmentChange) int { return strings.Compare(a.key, b.key) })
	return changes, diagnostics
}

// CD deduplicates builds by actual values. Only version bumps on existing keys
// require reading the current environment to distinguish rotation from a resend.
func (changes environmentChanges) affectsBuild(ctx context.Context, client pbconnect.APIServiceClient, id string) (bool, error) {
	if len(changes) == 0 {
		return false, nil
	}
	for _, change := range changes {
		if change.action != updateVariable {
			return true, nil
		}
	}
	current, err := client.GetEnvVars(ctx, &pb.ApplicationIdRequest{Id: id})
	if err != nil {
		return false, err
	}
	values := make(map[string]string, len(current.GetVariables()))
	for _, variable := range current.GetVariables() {
		if !variable.GetSystem() {
			values[variable.GetKey()] = variable.GetValue()
		}
	}
	for _, change := range changes {
		if value, ok := values[change.key]; !ok || value != change.value {
			return true, nil
		}
	}
	return false, nil
}

func (changes environmentChanges) apply(ctx context.Context, client pbconnect.APIServiceClient, id string, d *diag.Diagnostics) {
	for _, change := range changes {
		if change.action == deleteVariable {
			if _, err := client.DeleteEnvVar(ctx, &pb.DeleteApplicationEnvVarRequest{ApplicationId: id, Key: change.key}); err != nil {
				d.AddError("Unable to delete NeoShowcase application environment variable", err.Error())
				return
			}
			continue
		}
		if _, err := client.SetEnvVar(ctx, &pb.SetApplicationEnvVarRequest{ApplicationId: id, Key: change.key, Value: change.value}); err != nil {
			d.AddError("Unable to set NeoShowcase application environment variable", err.Error())
			return
		}
	}
}
