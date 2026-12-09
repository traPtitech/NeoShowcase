package testhelper

import (
	"regexp"
	"strings"
	"testing"
)

// TraefikRoute is a Traefik route given to ChooseTraefikRoute.
type TraefikRoute struct {
	Rule     string
	Priority int
}

var traefikPathMatcher = regexp.MustCompile("(PathPrefix|Path)\\(`([^`]*)`\\)")

// ChooseTraefikRoute returns the index of the route that Traefik chooses for a request to path: the route with the
// highest priority among those whose rule matches path. ok is false when no route matches.
//
// It understands only rules that join one Host with Path and PathPrefix matchers combined by ||, such as
// "Host(`a`) && (Path(`/x`) || PathPrefix(`/x/`))", and ignores Host, so all routes must be for the same host.
// It fails t when two matching routes share the highest priority, because Traefik then chooses either.
func ChooseTraefikRoute(t *testing.T, routes []TraefikRoute, path string) (index int, ok bool) {
	t.Helper()
	index = -1
	tie := false
	for i, r := range routes {
		if !traefikRuleMatchesPath(r.Rule, path) {
			continue
		}
		switch {
		case index < 0 || r.Priority > routes[index].Priority:
			index, tie = i, false
		case r.Priority == routes[index].Priority:
			tie = true
		}
	}
	if tie {
		t.Fatalf("several routes for %s share the highest priority %d", path, routes[index].Priority)
	}
	return index, index >= 0
}

func traefikRuleMatchesPath(rule, path string) bool {
	matchers := traefikPathMatcher.FindAllStringSubmatch(rule, -1)
	if len(matchers) == 0 {
		return true
	}
	for _, m := range matchers {
		if m[1] == "Path" && path == m[2] || m[1] == "PathPrefix" && strings.HasPrefix(path, m[2]) {
			return true
		}
	}
	return false
}
