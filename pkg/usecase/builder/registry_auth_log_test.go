package builder

import (
	"bytes"
	"context"
	"testing"

	domainbuilder "github.com/traPtitech/neoshowcase/pkg/domain/builder"
)

func TestDeniedRegistryAccessLog(t *testing.T) {
	var log bytes.Buffer
	config := domainbuilder.ImageConfig{Registry: domainbuilder.RegistryConfig{Addr: "localhost:5000"}, NamePrefix: "apps/", TmpNamePrefix: "tmp/"}
	denied := newDeniedRegistryAccessLog(config, "own-app", &log)
	denied.record(context.Background(), []string{"apps/team/other", "apps/team/other", "library/alpine"})
	want := "[ns-builder] Denied access to localhost:5000/apps/team/other: images of other apps cannot be read from the build of this app\n"
	if got := log.String(); got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}
