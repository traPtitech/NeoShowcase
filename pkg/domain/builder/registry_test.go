package builder

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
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
