package dockerimpl

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/test/testhelper"
)

// routerFor returns the router that Traefik chooses for path among routers.
func routerFor(t *testing.T, routers m, path string) m {
	t.Helper()
	var chosen []m
	var candidates []testhelper.TraefikRoute
	for _, r := range routers {
		router := r.(m)
		chosen = append(chosen, router)
		candidates = append(candidates, testhelper.TraefikRoute{Rule: router["rule"].(string), Priority: router["priority"].(int)})
	}
	i, ok := testhelper.ChooseTraefikRoute(t, candidates, path)
	if !ok {
		return nil
	}
	return chosen[i]
}

// traefik-forward-auth v4 は、ログインの最後に各ホストの /_oauth/ticket で ticket を受け取る。
// ticket が middleware を通らずにアプリに届くと、ログインが終わらないうえ、そのアプリの持ち主が
// 自分で選んだ nonce の ticket を使って、被害者としてそのホストにログインできる。
func TestBackend_routerBase_forwardAuthCallback(t *testing.T) {
	b := &Backend{}
	b.config.Routing.Traefik.PriorityOffset = 100
	b.config.Middleware.Sablier.Enable = true
	b.config.Domains = []*domainConf{{
		Domain: "*.example.com",
		Auth: &domainAuthConf{
			Available: true,
			Soft:      []string{"auth_soft@file"},
			Hard:      []string{"auth_hard@file"},
		},
	}}

	newWebsite := func(id, pathPrefix string, auth domain.AuthenticationType) *domain.Website {
		return &domain.Website{ID: id, FQDN: "app.example.com", PathPrefix: pathPrefix, StripPrefix: pathPrefix != "/", HTTPS: true, Authentication: auth}
	}
	// 同じホストの website を、それぞれ別のアプリ(別の持ち主)のものとして並べる。
	buildRouters := func(websites ...*domain.Website) m {
		cb := newRuntimeConfigBuilder()
		for _, w := range websites {
			app := &domain.Application{ID: w.ID, Config: domain.ApplicationConfig{
				AutoShutdown: domain.AutoShutdownConfig{Enabled: true, Startup: domain.StartupBehaviorBlocking},
			}}
			cb.addWebsite(b, app, w)
		}
		return cb.build()["http"].(m)["routers"].(m)
	}

	tests := []struct {
		name     string
		websites []*domain.Website
		path     string
		want     string
	}{
		{
			name: "パスの一部にだけ認証を付けても、ticketは認証のmiddlewareを通る",
			websites: []*domain.Website{
				newWebsite("open", "/", domain.AuthenticationTypeOff),
				newWebsite("admin", "/admin", domain.AuthenticationTypeHard),
			},
			path: "/_oauth/ticket",
			want: "auth_hard@file",
		},
		{
			name: "/_oauthを含むパスに認証のないwebsiteがあっても、ticketは認証のmiddlewareを通る",
			websites: []*domain.Website{
				newWebsite("root", "/", domain.AuthenticationTypeHard),
				newWebsite("steal", "/_oauth/ticket", domain.AuthenticationTypeOff),
			},
			path: "/_oauth/ticket",
			want: "auth_hard@file",
		},
		{
			name: "ホスト全体がsoftなら、パスの一部がhardでも/_oauth/logoutはsoftのmiddlewareを通る",
			websites: []*domain.Website{
				newWebsite("root", "/", domain.AuthenticationTypeSoft),
				newWebsite("admin", "/admin", domain.AuthenticationTypeHard),
			},
			path: "/_oauth/logout",
			want: "auth_soft@file",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := routerFor(t, buildRouters(tt.websites...), tt.path)

			require.NotNil(t, router)
			middlewares := router["middlewares"].([]string)
			require.NotEmpty(t, middlewares)
			assert.Equal(t, tt.want, middlewares[0])
		})
	}

	t.Run("/_oauthのrouterはプレフィックスを取り除かず、website自身のほかのmiddlewareとTLSの設定は引き継ぐ", func(t *testing.T) {
		admin := newWebsite("admin", "/admin", domain.AuthenticationTypeHard)
		routers := buildRouters(admin)
		router := routers[traefikName(admin)].(m)
		callback := routerFor(t, routers, "/_oauth/ticket")

		require.NotNil(t, callback)
		assert.Equal(t, []string{"auth_hard@file", sablierMiddlewareName(&domain.Application{ID: "admin"})}, callback["middlewares"])
		assert.Equal(t, router["service"], callback["service"])
		assert.Equal(t, router["entrypoints"], callback["entrypoints"])
		assert.Equal(t, router["tls"], callback["tls"])
	})

	t.Run("認証のないwebsiteには/_oauthのrouterを足さない", func(t *testing.T) {
		routers := buildRouters(newWebsite("admin", "/admin", domain.AuthenticationTypeOff))

		assert.Len(t, routers, 1)
	})
}

// 静的サイトの配信サーバーは X-Controller-App-Id でサイトを選ぶ。/_oauth のルートでこのヘッダを上書きしないと、
// クライアントが送った値で他のアプリの静的サイトを読める。
func TestBackend_addStaticSite_forwardAuthCallback(t *testing.T) {
	b := &Backend{}
	b.config.Domains = []*domainConf{{
		Domain: "*.example.com",
		Auth:   &domainAuthConf{Available: true, Soft: []string{"auth_soft@file"}},
	}}
	site := &domain.StaticSite{
		Application: &domain.Application{ID: "app1"},
		Website:     &domain.Website{ID: "web1", FQDN: "app.example.com", PathPrefix: "/docs", Authentication: domain.AuthenticationTypeSoft},
	}

	cb := newSSConfigBuilder()
	cb.addStaticSite(b, site)

	router := routerFor(t, cb.routers, "/_oauth/x")
	require.NotNil(t, router)
	assert.Contains(t, router["middlewares"], ssHeaderMiddlewareName(site))
}
