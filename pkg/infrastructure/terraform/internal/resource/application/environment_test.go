package application

import (
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func variables(t *testing.T, entries map[string]environmentVariableModel) types.Map {
	t.Helper()
	value, d := types.MapValueFrom(t.Context(), types.ObjectType{AttrTypes: environmentVariableAttributeTypes}, entries)
	if d.HasError() {
		t.Fatal(d)
	}
	return value
}

func TestPlanEnvironmentChanges(t *testing.T) {
	prior := variables(t, map[string]environmentVariableModel{"TOKEN": {Version: types.Int64Value(1)}})
	empty := variables(t, map[string]environmentVariableModel{})
	next := variables(t, map[string]environmentVariableModel{"TOKEN": {Version: types.Int64Value(2)}})
	for _, tc := range []struct {
		name          string
		before, after types.Map
		value         string
		want          environmentChanges
		wantBuild     bool
	}{
		{"unchanged version", prior, prior, "other", nil, false},
		{"add empty value", empty, next, "", environmentChanges{{key: "TOKEN", action: addVariable}}, true},
		{"delete", prior, empty, "", environmentChanges{{key: "TOKEN", action: deleteVariable}}, true},
		{"resend", prior, next, "original", environmentChanges{{key: "TOKEN", action: updateVariable, value: "original"}}, false},
		{"rotate", prior, next, "other", environmentChanges{{key: "TOKEN", action: updateVariable, value: "other"}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := variables(t, map[string]environmentVariableModel{"TOKEN": {Value: types.StringValue(tc.value)}})
			if tc.after.Equal(empty) {
				cfg = empty
			}
			changes, d := planEnvironmentChanges(t.Context(), tc.after, cfg, tc.before)
			if d.HasError() {
				t.Fatal(d)
			}
			if !slices.Equal(changes, tc.want) {
				t.Fatal("unexpected environment change plan")
			}
			client := &applicationClient{value: "original"}
			affects, err := changes.affectsBuild(t.Context(), client, "app")
			if err != nil || affects != tc.wantBuild {
				t.Fatalf("affects build = %t, %v, want %t", affects, err, tc.wantBuild)
			}
		})
	}
}

func TestMissingValueRejectsWholeEnvironmentPlan(t *testing.T) {
	prior := variables(t, map[string]environmentVariableModel{"DELETE": {Version: types.Int64Value(1)}})
	next := variables(t, map[string]environmentVariableModel{"TOKEN": {Version: types.Int64Value(1)}})
	changes, d := planEnvironmentChanges(t.Context(), next, next, prior)
	if !d.HasError() || len(changes) != 0 {
		t.Fatal("missing write-only value must prevent partial deletion")
	}
}
