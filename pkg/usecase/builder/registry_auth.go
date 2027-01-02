package builder

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync"

	"github.com/moby/buildkit/session"

	"github.com/traPtitech/neoshowcase/pkg/domain/builder"
	"github.com/traPtitech/neoshowcase/pkg/domain/image"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/registry"
)

// authSessions returns the sessions for a solve that builds the app, which give buildkitd access only to the app's
// repositories in the registry. It writes the denied access to the repositories of other apps to buildLog.
func (s *ServiceImpl) authSessions(appID string, buildLog io.Writer) []session.Attachable {
	if s.imageConfig.Registry.Username == "" && s.imageConfig.Registry.Password == "" {
		return nil
	}
	denied := newDeniedRegistryAccessLog(s.imageConfig, appID, buildLog)
	return []session.Attachable{registry.NewScopedBuildkitAuth(s.imageConfig.Registry, s.imageConfig.AppRepositories(appID), denied.record)}
}

// deniedRegistryAccessLog writes the registry access denied to the build of an app.
type deniedRegistryAccessLog struct {
	imageConfig builder.ImageConfig
	appID       string
	buildLog    io.Writer

	mu       sync.Mutex
	recorded map[string]struct{}
}

func newDeniedRegistryAccessLog(imageConfig builder.ImageConfig, appID string, buildLog io.Writer) *deniedRegistryAccessLog {
	return &deniedRegistryAccessLog{
		imageConfig: imageConfig,
		appID:       appID,
		buildLog:    buildLog,
		recorded:    map[string]struct{}{},
	}
}

// record writes the denied repositories of other apps to the logs, once per repository.
// Repositories outside the apps are not recorded, since builds may pull public images from the registry.
func (l *deniedRegistryAccessLog) record(ctx context.Context, repos []string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	for _, repo := range repos {
		if !l.imageConfig.IsAppRepository(repo) {
			continue
		}
		if _, ok := l.recorded[repo]; ok {
			continue
		}
		l.recorded[repo] = struct{}{}
		slog.WarnContext(ctx, "denied registry access to the repository of another app", "app_id", l.appID, "repository", repo)
		_, _ = fmt.Fprintf(l.buildLog, "[ns-builder] Denied access to %s: images of other apps cannot be read from the build of this app\n", image.Repository{Registry: l.imageConfig.Registry.Addr, Path: repo})
	}
}
