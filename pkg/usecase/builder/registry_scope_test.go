package builder

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var testAllowedRepos = []string{"ns-apps/abc", "ns-apps-tmp/abc"}

func TestPartitionScopes(t *testing.T) {
	tests := []struct {
		name       string
		scopes     []string
		wantKept   []string
		wantDenied []string
	}{
		{
			name:     "keeps the scopes of the allowed repositories",
			scopes:   []string{"repository:ns-apps/abc:pull,push", "repository:ns-apps-tmp/abc:pull"},
			wantKept: []string{"repository:ns-apps/abc:pull,push", "repository:ns-apps-tmp/abc:pull"},
		},
		{
			name:       "drops the scopes of other repositories",
			scopes:     []string{"repository:ns-apps/abc:pull,push", "repository:ns-apps/xyz:pull"},
			wantKept:   []string{"repository:ns-apps/abc:pull,push"},
			wantDenied: []string{"ns-apps/xyz"},
		},
		{
			name:       "keeps nothing when no scope is allowed",
			scopes:     []string{"repository:ns-apps/xyz:pull"},
			wantDenied: []string{"ns-apps/xyz"},
		},
		{
			name:       "does not match the allowed repository as a prefix",
			scopes:     []string{"repository:ns-apps/abcd:pull", "repository:ns-apps/ab:pull"},
			wantDenied: []string{"ns-apps/abcd", "ns-apps/ab"},
		},
		{
			name:       "checks each of space-separated scopes",
			scopes:     []string{"repository:ns-apps/abc:pull repository:ns-apps/xyz:pull"},
			wantKept:   []string{"repository:ns-apps/abc:pull"},
			wantDenied: []string{"ns-apps/xyz"},
		},
		{
			name:   "drops scopes of other resource types",
			scopes: []string{"registry:catalog:*", "repository(plugin):ns-apps/abc:pull"},
		},
		{
			name:   "drops malformed scopes",
			scopes: []string{"repository:ns-apps/abc", "repository"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kept, denied := partitionScopes(tt.scopes, testAllowedRepos)
			assert.Equal(t, tt.wantKept, kept)
			assert.Equal(t, tt.wantDenied, denied)
		})
	}
}

func TestPartitionScopes_DoesNotModifyArgument(t *testing.T) {
	scopes := []string{"repository:ns-apps/xyz:pull", "repository:ns-apps/abc:pull"}
	partitionScopes(scopes, testAllowedRepos)
	assert.Equal(t, []string{"repository:ns-apps/xyz:pull", "repository:ns-apps/abc:pull"}, scopes)
}

func TestScopesAllowed(t *testing.T) {
	tests := []struct {
		name   string
		scopes []string
		want   bool
	}{
		{name: "all allowed", scopes: []string{"repository:ns-apps/abc:pull,push", "repository:ns-apps-tmp/abc:pull"}, want: true},
		{name: "one not allowed", scopes: []string{"repository:ns-apps/abc:pull", "repository:ns-apps/xyz:pull"}, want: false},
		{name: "not allowed in a space-separated scope", scopes: []string{"repository:ns-apps/abc:pull repository:ns-apps/xyz:pull"}, want: false},
		{name: "other resource type", scopes: []string{"registry:catalog:*"}, want: false},
		{name: "no scope", scopes: nil, want: false},
		{name: "empty scope", scopes: []string{""}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, scopesAllowed(tt.scopes, testAllowedRepos))
		})
	}
}
