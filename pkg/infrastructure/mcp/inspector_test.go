//go:build mcpcompat

package mcp

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMCPInspector(t *testing.T) {
	for _, tc := range toolCatalogs {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(tc.handler())
			defer server.Close()
			inspect := func(t *testing.T, args ...string) []byte {
				t.Helper()
				flags := []string{"--cli", server.URL + "/mcp", "--transport", "http", "--header", "Authorization: Bearer " + testBearerToken, "--method"}
				cmd := exec.CommandContext(t.Context(), "mcp-inspector", append(flags, args...)...)
				var stderr bytes.Buffer
				cmd.Stderr = &stderr
				out, err := cmd.Output()
				require.NoError(t, err, "%s: %s", args, stderr.String())
				if stderr.Len() > 0 {
					t.Log(stderr.String())
				}
				return out
			}

			// Inspector can silently drop incompatible tools even when --strict succeeds.
			var catalog struct{ Tools []struct{ Name string } }
			require.NoError(t, json.Unmarshal(inspect(t, "tools/list", "--strict"), &catalog))
			var names []string
			for _, tool := range catalog.Tools {
				names = append(names, tool.Name)
			}
			require.ElementsMatch(t, tc.want, names)

			for _, name := range tc.want {
				t.Run(name, func(t *testing.T) {
					args := []string{"tools/call", "--tool-name", name}
					if name != "list_applications" {
						args = append(args, "--tool-arg", "application_id=shop")
					}
					if name == "get_build" {
						args = append(args, "--tool-arg", "build_id=build")
					}
					var result struct {
						IsError           bool
						StructuredContent map[string]json.RawMessage
					}
					require.NoError(t, json.Unmarshal(inspect(t, args...), &result))
					require.False(t, result.IsError)
					require.NotEmpty(t, result.StructuredContent)
				})
			}
		})
	}
}
