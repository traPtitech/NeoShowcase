package k8simpl

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	traefikv1alpha1 "github.com/traefik/traefik/v3/pkg/provider/kubernetes/crd/traefikio/v1alpha1"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/test/testhelper"
)

// routeFor returns the route that Traefik chooses for path among the routes of ingressRoutes.
func routeFor(t *testing.T, ingressRoutes []*traefikv1alpha1.IngressRoute, path string) *traefikv1alpha1.Route {
	t.Helper()
	var routes []*traefikv1alpha1.Route
	var candidates []testhelper.TraefikRoute
	for _, ir := range ingressRoutes {
		for i := range ir.Spec.Routes {
			routes = append(routes, &ir.Spec.Routes[i])
			candidates = append(candidates, testhelper.TraefikRoute{Rule: ir.Spec.Routes[i].Match, Priority: ir.Spec.Routes[i].Priority})
		}
	}
	i, ok := testhelper.ChooseTraefikRoute(t, candidates, path)
	if !ok {
		return nil
	}
	return routes[i]
}

// traefik-forward-auth v4 は、ログインの最後に各ホストの /_oauth/ticket で ticket を受け取る。
// ticket が middleware を通らずにアプリに届くと、ログインが終わらないうえ、そのアプリの持ち主が
// 自分で選んだ nonce の ticket を使って、被害者としてそのホストにログインできる。
func TestBackend_ingressRoute_forwardAuthCallback(t *testing.T) {
	soft := traefikv1alpha1.MiddlewareRef{Name: "auth-soft", Namespace: "auth"}
	hard := traefikv1alpha1.MiddlewareRef{Name: "auth-hard", Namespace: "auth"}

	b := newSpecTestBackend(t)
	b.config.Routing.Traefik.PriorityOffset = 100
	b.config.Middleware.Sablier.Enable = true
	b.config.Domains = []*domainConf{{
		Domain: "*.example.com",
		Auth: &domainAuthConf{
			Available: true,
			Soft:      []middleware{{Name: soft.Name, Namespace: soft.Namespace}},
			Hard:      []middleware{{Name: hard.Name, Namespace: hard.Namespace}},
		},
	}}

	newApp := func(id string) *domain.Application {
		return &domain.Application{ID: id, Config: domain.ApplicationConfig{
			AutoShutdown: domain.AutoShutdownConfig{Enabled: true, Startup: domain.StartupBehaviorBlocking},
			BuildConfig:  &domain.BuildConfigRuntimeBuildpack{},
		}}
	}
	newWebsite := func(id, pathPrefix string, auth domain.AuthenticationType) *domain.Website {
		return &domain.Website{ID: id, FQDN: "app.example.com", PathPrefix: pathPrefix, StripPrefix: pathPrefix != "/", HTTPPort: 80, Authentication: auth}
	}
	// 同じホストの website を、それぞれ別のアプリ(別の持ち主)のものとして並べる。
	ingressRoutes := func(websites ...*domain.Website) []*traefikv1alpha1.IngressRoute {
		var irs []*traefikv1alpha1.IngressRoute
		for _, w := range websites {
			app := newApp(w.ID)
			ir, _ := b.ingressRoute(app, w, b.runtimeServiceRef(app, w))
			irs = append(irs, ir)
		}
		return irs
	}

	tests := []struct {
		name     string
		websites []*domain.Website
		path     string
		want     traefikv1alpha1.MiddlewareRef
	}{
		{
			name: "パスの一部にだけ認証を付けても、ticketは認証のmiddlewareを通る",
			websites: []*domain.Website{
				newWebsite("open", "/", domain.AuthenticationTypeOff),
				newWebsite("admin", "/admin", domain.AuthenticationTypeHard),
			},
			path: "/_oauth/ticket",
			want: hard,
		},
		{
			name: "/_oauthを含むパスに認証のないwebsiteがあっても、ticketは認証のmiddlewareを通る",
			websites: []*domain.Website{
				newWebsite("root", "/", domain.AuthenticationTypeHard),
				newWebsite("steal", "/_oauth/ticket", domain.AuthenticationTypeOff),
			},
			path: "/_oauth/ticket",
			want: hard,
		},
		{
			name: "ホスト全体がsoftなら、パスの一部がhardでも/_oauth/logoutはsoftのmiddlewareを通る",
			websites: []*domain.Website{
				newWebsite("root", "/", domain.AuthenticationTypeSoft),
				newWebsite("admin", "/admin", domain.AuthenticationTypeHard),
			},
			path: "/_oauth/logout",
			want: soft,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			route := routeFor(t, ingressRoutes(tt.websites...), tt.path)

			require.NotNil(t, route)
			require.NotEmpty(t, route.Middlewares)
			assert.Equal(t, tt.want, route.Middlewares[0])
		})
	}

	t.Run("/_oauthのルートはプレフィックスを取り除かず、website自身のほかのmiddlewareは通す", func(t *testing.T) {
		route := routeFor(t, ingressRoutes(newWebsite("admin", "/admin", domain.AuthenticationTypeHard)), "/_oauth/ticket")

		require.NotNil(t, route)
		assert.Equal(t, []traefikv1alpha1.MiddlewareRef{hard, {Name: sablierMiddlewareName("admin")}}, route.Middlewares)
	})

	t.Run("認証のないwebsiteには/_oauthのルートを足さない", func(t *testing.T) {
		irs := ingressRoutes(newWebsite("admin", "/admin", domain.AuthenticationTypeOff))

		require.Len(t, irs, 1)
		assert.Len(t, irs[0].Spec.Routes, 1)
	})
}

// 静的サイトの配信サーバーは X-Controller-App-Id でサイトを選ぶ。/_oauth のルートでこのヘッダを上書きしないと、
// クライアントが送った値で他のアプリの静的サイトを読める。
func TestBackend_ssResources_forwardAuthCallback(t *testing.T) {
	b := newSpecTestBackend(t)
	b.config.Domains = []*domainConf{{
		Domain: "*.example.com",
		Auth:   &domainAuthConf{Available: true, Soft: []middleware{{Name: "auth-soft", Namespace: "auth"}}},
	}}
	site := &domain.StaticSite{
		Application: &domain.Application{ID: "app1"},
		Website:     &domain.Website{ID: "web1", FQDN: "app.example.com", PathPrefix: "/docs", Authentication: domain.AuthenticationTypeSoft},
	}

	var rsc resources
	b.ssResources(&rsc, []*domain.StaticSite{site})

	route := routeFor(t, rsc.ingressRoutes, "/_oauth/x")
	require.NotNil(t, route)
	assert.Contains(t, route.Middlewares, traefikv1alpha1.MiddlewareRef{Name: ssHeaderMiddlewareName(site)})
}
