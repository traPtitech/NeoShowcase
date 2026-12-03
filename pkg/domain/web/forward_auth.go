package web

import "fmt"

// ForwardAuthCallbackRouting returns the Traefik rule and priority of the route that sends the callback path of
// traefik-forward-auth (/_oauth) and the paths under it on fqdn through the forward auth middleware.
// Every website with authentication needs this route, because forward auth hands over a login at /_oauth/ticket on
// each host, and the request must not reach a route of the same host without the middleware; see
// https://github.com/traPtitech/traefik-forward-auth#routing-the-callback-path
//
// The priority, based on the rule length like that of website routes, is higher than that of any website route
// whose path prefix can match /_oauth/ticket. It does not include the priority offset of the backend.
// soft reports whether the route uses the middleware for soft authentication.
func ForwardAuthCallbackRouting(fqdn string, soft bool) (rule string, priority int) {
	rule = fmt.Sprintf("Host(`%s`) && (Path(`/_oauth`) || PathPrefix(`/_oauth/`))", fqdn)
	priority = len(rule)
	// Websites with soft and hard authentication on the same host each add a route with the same rule.
	// The soft one wins because /_oauth/login and /_oauth/logout, which soft websites link to,
	// act as login and logout only through the middleware for soft authentication.
	if soft {
		priority++
	}
	return rule, priority
}
