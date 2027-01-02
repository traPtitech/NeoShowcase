package web

import "fmt"

func WebsiteRoutingRule(fqdn, pathPrefix string) string {
	if pathPrefix == "/" {
		return fmt.Sprintf("Host(`%s`)", fqdn)
	}
	return fmt.Sprintf("Host(`%s`) && PathPrefix(`%s`)", fqdn, pathPrefix)
}
