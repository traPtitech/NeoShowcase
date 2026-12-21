package builder

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"

	"github.com/samber/lo"

	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/domain"
)

// logWriter keeps the build log and streams it to the controller.
// It is safe for concurrent use. Writes after Close are kept but no longer streamed.
type logWriter struct {
	buildID string

	mu     sync.Mutex
	send   chan<- []byte
	closed bool
	buf    bytes.Buffer
}

func newLogWriter(buildID string, client domain.ControllerBuilderServiceClient) *logWriter {
	send := make(chan []byte, 50)
	go func() {
		ctx := context.Background()
		err := client.StreamBuildLog(ctx, buildID, send)
		if err != nil {
			slog.WarnContext(ctx, "failed to send build log", "build_id", buildID, "error", err)
		}
	}()
	return &logWriter{
		buildID: buildID,
		send:    send,
	}
}

func (l *logWriter) Write(p []byte) (n int, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	n, err = l.buf.Write(p)
	if err != nil || l.closed {
		return
	}
	// Make a copy to send to another goroutine
	// From io.Writer's document: Implementations must not retain p.
	toSend := make([]byte, len(p))
	copy(toSend, p)
	// Non-blocking send may drop logs - complete log is to be sent on finishing build
	select {
	case l.send <- toSend:
	default:
	}
	return
}

// Close stops streaming the log.
func (l *logWriter) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !l.closed {
		l.closed = true
		close(l.send)
	}
	return nil
}

// Bytes returns a copy of the whole log written so far.
func (l *logWriter) Bytes() []byte {
	l.mu.Lock()
	defer l.mu.Unlock()

	return bytes.Clone(l.buf.Bytes())
}

type state struct {
	app       *domain.Application
	envs      []*domain.Environment
	build     *domain.Build
	repo      *domain.Repository
	logWriter *logWriter

	repositoryTempDir string
	artifactTempFile  *os.File
	done              chan struct{}

	staticDest string
}

func newState(app *domain.Application, envs []*domain.Environment, build *domain.Build, repo *domain.Repository, client domain.ControllerBuilderServiceClient) (*state, error) {
	st := &state{
		app:       app,
		envs:      envs,
		build:     build,
		repo:      repo,
		logWriter: newLogWriter(build.ID, client),
		done:      make(chan struct{}),
	}
	var err error
	st.repositoryTempDir, err = os.MkdirTemp("", "repository-")
	if err != nil {
		return nil, oops.Wrapf(err, "creating tmp repository dir")
	}
	st.artifactTempFile, err = os.CreateTemp("", "artifacts-")
	if err != nil {
		return nil, oops.Wrapf(err, "creating tmp artifact file")
	}
	return st, nil
}

func (s *state) appEnv() map[string]string {
	return lo.SliceToMap(s.envs, (*domain.Environment).GetKV)
}

func (st *state) deployType() domain.DeployType {
	return st.app.Config.BuildConfig.BuildType().DeployType()
}

func (s *state) Done() {
	_ = s.logWriter.Close()
	_ = os.RemoveAll(s.repositoryTempDir)
	_ = os.Remove(s.artifactTempFile.Name())
	close(s.done)
}

func (s *state) Wait() {
	<-s.done
}

func (s *state) Logger() io.Writer {
	return s.logWriter
}

func (s *state) WriteLog(a ...any) {
	_, _ = fmt.Fprintln(s.logWriter, a...)
}
