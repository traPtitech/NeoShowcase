package registry

import (
	"slices"
	"strings"
)

// partitionScopes splits the token scopes into the scopes of the allowed repositories (kept),
// and the repositories of the other repository scopes (denied).
// Scopes of other resource types are in neither.
func partitionScopes(scopes []string, allowedRepos []string) (kept []string, denied []string) {
	for _, scope := range splitScopes(scopes) {
		repo, ok := scopeRepository(scope)
		if !ok {
			continue
		}
		if slices.Contains(allowedRepos, repo) {
			kept = append(kept, scope)
		} else {
			denied = append(denied, repo)
		}
	}
	return kept, denied
}

// scopesAllowed reports whether there is at least one scope and every scope is of an allowed repository.
func scopesAllowed(scopes []string, allowedRepos []string) bool {
	split := splitScopes(scopes)
	kept, _ := partitionScopes(split, allowedRepos)
	return len(split) > 0 && len(kept) == len(split)
}

// splitScopes splits each of scopes that may hold several scopes separated by spaces.
func splitScopes(scopes []string) []string {
	var split []string
	for _, s := range scopes {
		split = append(split, strings.Fields(s)...)
	}
	return split
}

// scopeRepository returns the repository name of a scope of the form "repository:<name>:<actions>".
// See https://distribution.github.io/distribution/spec/auth/scope/ for the format.
func scopeRepository(scope string) (string, bool) {
	parts := strings.SplitN(scope, ":", 3)
	if len(parts) != 3 || parts[0] != "repository" {
		return "", false
	}
	return parts[1], true
}
