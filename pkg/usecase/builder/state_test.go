package builder

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/test/mocks"
)

func newDrainedLogWriter() *logWriter {
	return newLogWriter("build", &mocks.ControllerBuilderServiceClientMock{
		StreamBuildLogFunc: func(_ context.Context, _ string, send <-chan []byte) error {
			for range send {
			}
			return nil
		},
	})
}

// The registry auth session writes to the build log from gRPC handler goroutines,
// while the progress display and the build steps write from their own.
func TestLogWriter_ConcurrentWrites(t *testing.T) {
	l := newDrainedLogWriter()
	defer l.Close()

	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() {
			for j := range 100 {
				_, _ = fmt.Fprintf(l, "line %d-%d\n", i, j)
			}
		})
	}
	wg.Wait()

	require.Equal(t, 1000, strings.Count(string(l.Bytes()), "\n"))
}

// A gRPC handler of the session may still be running when the build ends.
func TestLogWriter_WriteAfterClose(t *testing.T) {
	l := newDrainedLogWriter()
	_, _ = l.Write([]byte("before\n"))
	require.NoError(t, l.Close())

	require.NotPanics(t, func() { _, _ = l.Write([]byte("after\n")) })
	require.Contains(t, string(l.Bytes()), "before\n")
}
