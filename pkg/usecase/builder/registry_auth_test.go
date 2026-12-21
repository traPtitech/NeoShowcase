package builder

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/traPtitech/neoshowcase/pkg/domain/builder"
)

func TestDeniedRegistryAccessLog_RecordsRepositoriesOfOtherAppsOnce(t *testing.T) {
	imageConfig := builder.ImageConfig{
		Registry:      builder.RegistryConfig{Addr: "registry.ns.trap.jp"},
		NamePrefix:    "ns-apps/",
		TmpNamePrefix: "ns-apps-tmp/",
	}
	var buildLog bytes.Buffer
	l := newDeniedRegistryAccessLog(imageConfig, "abc", &buildLog)
	ctx := context.Background()

	l.record(ctx, []string{"ns-apps/xyz"})
	l.record(ctx, []string{"ns-apps/xyz", "ns-apps-tmp/xyz"})
	l.record(ctx, []string{"library/node"})

	log := buildLog.String()
	assert.Equal(t, 1, strings.Count(log, "registry.ns.trap.jp/ns-apps/xyz"), log)
	assert.Equal(t, 1, strings.Count(log, "registry.ns.trap.jp/ns-apps-tmp/xyz"), log)
	assert.NotContains(t, log, "library/node")
}
