package dockerimpl

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/samber/lo"
	"github.com/samber/oops"
	"gopkg.in/yaml.v3"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/domain/web"
)

type (
	m map[string]any
	a []any
)

func (b *Backend) routerBase(app *domain.Application, website *domain.Website, svcName string) (router m, callbackRouter m, middlewares m) {
	middlewares = make(m)

	var entrypoints []string
	if website.HTTPS {
		entrypoints = append(entrypoints, web.TraefikHTTPSEntrypoint)
	} else {
		entrypoints = append(entrypoints, web.TraefikHTTPEntrypoint)
	}

	authConfig := b.targetAuth(website.FQDN)
	if authConfig == nil && website.Authentication != domain.AuthenticationTypeOff {
		slog.WarnContext(context.Background(), "auth config not available", "fqdn", website.FQDN)
	}
	authNames := authMiddlewareNames(authConfig, website.Authentication)
	middlewareNames := slices.Clone(authNames)
	// The callback router takes the middlewares of the website except StripPrefix, which does not apply to /_oauth.
	callbackMiddlewareNames := slices.Clone(authNames)

	if b.useSablier(app) {
		middlewareName := sablierMiddlewareName(app)
		middlewareNames = append(middlewareNames, middlewareName)
		callbackMiddlewareNames = append(callbackMiddlewareNames, middlewareName)
		middlewares[middlewareName] = b.sablierMiddleware(app)
	}

	var rule string
	if website.PathPrefix == "/" {
		rule = fmt.Sprintf("Host(`%s`)", website.FQDN)
	} else {
		rule = fmt.Sprintf("Host(`%s`) && PathPrefix(`%s`)", website.FQDN, website.PathPrefix)
		if website.StripPrefix {
			middlewareName := stripMiddlewareName(website)
			middlewareNames = append(middlewareNames, middlewareName)
			middlewares[middlewareName] = m{
				"stripPrefix": m{
					"prefixes": []string{website.PathPrefix},
				},
			}
		}
	}

	priorityOffset := b.config.Routing.Traefik.PriorityOffset
	priority := len(rule) + priorityOffset

	router = m{
		"entrypoints": entrypoints,
		"middlewares": middlewareNames,
		"rule":        rule,
		"priority":    priority,
		"service":     svcName,
	}

	if website.HTTPS {
		targetDomain := b.config.TLS.Wildcard.Domains.TLSTargetDomain(website)
		router["tls"] = m{
			"certResolver": b.config.TLS.CertResolver,
			"domains": a{
				m{"main": targetDomain},
			},
		}
	}

	if len(authNames) > 0 {
		callbackRule, callbackPriority := web.ForwardAuthCallbackRouting(website.FQDN, website.Authentication == domain.AuthenticationTypeSoft)
		callbackRouter = maps.Clone(router)
		callbackRouter["rule"] = callbackRule
		callbackRouter["priority"] = callbackPriority + priorityOffset
		callbackRouter["middlewares"] = callbackMiddlewareNames
	}

	return router, callbackRouter, middlewares
}

func authMiddlewareNames(authConfig *domainAuthConf, authentication domain.AuthenticationType) []string {
	if authConfig == nil {
		return nil
	}
	switch authentication {
	case domain.AuthenticationTypeSoft:
		return authConfig.Soft
	case domain.AuthenticationTypeHard:
		return authConfig.Hard
	}
	return nil
}

type runtimeConfigBuilder struct {
	routers     m
	middlewares m
	services    m
}

func newRuntimeConfigBuilder() *runtimeConfigBuilder {
	return &runtimeConfigBuilder{
		routers:     make(m),
		middlewares: make(m),
		services:    make(m),
	}
}

func (b *runtimeConfigBuilder) addWebsite(backend *Backend, app *domain.Application, website *domain.Website) {
	svcName := traefikName(website)

	router, callbackRouter, middlewares := backend.routerBase(app, website, svcName)

	netName := networkName(app.ID)
	svc := m{
		"loadBalancer": m{
			"servers": a{
				m{"url": fmt.Sprintf(
					"%s://%s:%d/",
					lo.Ternary(website.H2C, "h2c", "http"),
					netName,
					website.HTTPPort,
				)},
			},
		},
	}

	b.routers[svcName] = router
	if callbackRouter != nil {
		b.routers[callbackRouterName(website)] = callbackRouter
	}
	maps.Copy(b.middlewares, middlewares)
	b.services[svcName] = svc
}

func (b *runtimeConfigBuilder) build() m {
	http := make(m)

	if len(b.routers) > 0 {
		http["routers"] = b.routers
	}
	if len(b.middlewares) > 0 {
		http["middlewares"] = b.middlewares
	}
	if len(b.services) > 0 {
		http["services"] = b.services
	}

	if len(http) == 0 {
		return nil
	}
	return m{
		"http": http,
	}
}

func (b *Backend) writeConfig(filename string, config any) error {
	file, err := os.OpenFile(filepath.Join(b.config.ConfDir, filename), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		return oops.Wrapf(err, "opening config file")
	}
	defer file.Close()
	enc := yaml.NewEncoder(file)
	defer enc.Close()
	return enc.Encode(config)
}

func (b *Backend) sablierMiddleware(app *domain.Application) m {
	// ref: https://sablierapp.dev/#/plugins/traefik?id=configure-the-plugin-using-the-dynamic-configuration
	var config = m{
		"sablierUrl":      b.config.Middleware.Sablier.SablierURL,
		"group":           sablierGroupName(app.ID),
		"sessionDuration": b.config.Middleware.Sablier.SessionDuration,
	}

	switch app.Config.AutoShutdown.Startup {
	case domain.StartupBehaviorLoadingPage:
		config["dynamic"] = m{
			"displayName": app.Name,
			"showDetails": "true",
			"theme":       b.config.Middleware.Sablier.Dynamic.Theme,
		}
	case domain.StartupBehaviorBlocking:
		config["blocking"] = m{
			"timeout": b.config.Middleware.Sablier.Blocking.Timeout,
		}
	}

	return m{
		"plugin": m{
			"sablier": config,
		},
	}
}

func (b *Backend) TLSTargetDomain(website *domain.Website) (host string, ok bool) {
	if website.HTTPS {
		return b.config.TLS.Wildcard.Domains.TLSTargetDomain(website), true
	}
	return "", false
}
