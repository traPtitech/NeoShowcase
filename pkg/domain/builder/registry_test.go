package builder

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/traPtitech/neoshowcase/pkg/domain/image"
)

var testImageConfig = ImageConfig{
	Registry:      RegistryConfig{Addr: "registry.ns.trap.jp"},
	NamePrefix:    "ns-apps/",
	TmpNamePrefix: "ns-apps-tmp/",
}

func TestImageConfig_AppRepositories(t *testing.T) {
	repos := testImageConfig.AppRepositories("abc")

	assert.ElementsMatch(t, []string{"ns-apps/abc", "ns-apps-tmp/abc"}, repos)
	for _, image := range []string{testImageConfig.ImageName("abc"), testImageConfig.TmpImageName("abc")} {
		assert.Contains(t, repos, strings.TrimPrefix(image, "registry.ns.trap.jp/"))
	}
}

func TestImageConfig_IsAppRepository(t *testing.T) {
	tests := []struct {
		repo string
		want bool
	}{
		{repo: "ns-apps/xyz", want: true},
		{repo: "ns-apps-tmp/xyz", want: true},
		{repo: "ns-apps/abc", want: true},
		{repo: "library/node", want: false},
		{repo: "ns-apps", want: false},
		{repo: "ns-apps-public/xyz", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.repo, func(t *testing.T) {
			assert.Equal(t, tt.want, testImageConfig.IsAppRepository(tt.repo))
		})
	}
}

func TestImageRepository(t *testing.T) {
	config := ImageConfig{Registry: RegistryConfig{Addr: "localhost:5000"}, NamePrefix: "apps/", TmpNamePrefix: "tmp-"}
	tests := []struct {
		name       string
		repository image.Repository
		want       string
	}{
		{"runtime", config.ImageRepository("app"), "localhost:5000/apps/app:build"},
		{"temporary", config.TmpImageRepository("app"), "localhost:5000/tmp-app:build"},
		{"empty prefix", image.Repository{Registry: "registry", Path: "app"}, "registry/app:build"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.repository.WithTag("build").String(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
