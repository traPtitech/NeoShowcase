package builder

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/samber/oops"

	buildkit "github.com/moby/buildkit/client"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/domain/builder"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/git"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pbconvert"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/registry"
	"github.com/traPtitech/neoshowcase/pkg/util/loop"
	"github.com/traPtitech/neoshowcase/pkg/util/retry"
)

type Config struct {
	StepTimeout time.Duration
}

type Service interface {
	Start(ctx context.Context) error
	Shutdown(ctx context.Context) error
}

type ServiceImpl struct {
	config    *Config
	client    domain.ControllerBuilderServiceClient
	buildkit  *buildkit.Client
	buildpack builder.BuildpackBackend
	regclient builder.RegistryClient
	gitsvc    domain.GitService

	imageConfig builder.ImageConfig

	state       *state
	stateCancel func()
	statusLock  sync.Mutex
	response    chan<- *pb.BuilderResponse

	// lifetime is done once the service is shut down, which may happen before Start is called.
	lifetime    context.Context
	endLifetime func()
}

func NewService(
	config *Config,
	client domain.ControllerBuilderServiceClient,
	buildkit *buildkit.Client,
	buildpack builder.BuildpackBackend,
) (*ServiceImpl, error) {
	systemInfo, err := client.GetBuilderSystemInfo(context.Background())
	if err != nil {
		return nil, oops.Wrapf(err, "getting builder system info")
	}
	// FIXME: git service should be injected via DI,
	// but it's currently created here because it requires a public key
	// derived from a runtime value (SSHKey from systemInfo).
	pubKey, err := domain.IntoPublicKey(systemInfo.SSHKey)
	if err != nil {
		return nil, oops.Wrapf(err, "converting into public key")
	}
	gitsvc := git.NewService(pubKey)
	return newService(config, client, buildkit, buildpack, gitsvc, systemInfo.ImageConfig), nil
}

func newService(
	config *Config,
	client domain.ControllerBuilderServiceClient,
	buildkit *buildkit.Client,
	buildpack builder.BuildpackBackend,
	gitsvc domain.GitService,
	imageConfig builder.ImageConfig,
) *ServiceImpl {
	lifetime, endLifetime := context.WithCancel(context.Background())
	return &ServiceImpl{
		config:    config,
		client:    client,
		buildkit:  buildkit,
		buildpack: buildpack,
		regclient: registry.NewClient(imageConfig),
		gitsvc:    gitsvc,

		imageConfig: imageConfig,

		lifetime:    lifetime,
		endLifetime: endLifetime,
	}
}

func (s *ServiceImpl) destImage(app *domain.Application, build *domain.Build) string {
	return s.imageConfig.ImageRepository(app.ID).WithTag(build.ID).String()
}

func (s *ServiceImpl) tmpDestImage(app *domain.Application, build *domain.Build) string {
	return s.imageConfig.TmpImageRepository(app.ID).WithTag(build.ID).String()
}

func (s *ServiceImpl) imageTag(build *domain.Build) string {
	return build.ID
}

func (s *ServiceImpl) Start(_ context.Context) error {
	ctx := s.lifetime
	// Resources of builds of the previous process are reclaimed before taking builds, since the reclaim deletes every one of them.
	if err := s.buildpack.ReclaimOrphans(ctx); err != nil {
		return oops.Wrapf(err, "reclaiming resources of interrupted builds")
	}

	s.statusLock.Lock()
	defer s.statusLock.Unlock()
	if ctx.Err() != nil {
		return nil // Shut down while reclaiming.
	}

	response := make(chan *pb.BuilderResponse, 100)
	s.response = response

	go retry.Do(ctx, func(ctx context.Context) error {
		return s.client.ConnectBuilder(ctx, s.onRequest, response)
	}, "connect to controller")
	go loop.Loop(ctx, s.prune, 1*time.Hour, false)
	go loop.Loop(ctx, s.reclaimEnded, 10*time.Minute, true)

	return nil
}

func (s *ServiceImpl) Shutdown(_ context.Context) error {
	s.statusLock.Lock()
	defer s.statusLock.Unlock()
	s.endLifetime()
	if s.stateCancel != nil {
		s.stateCancel()
	}
	return nil
}

func (s *ServiceImpl) prune(ctx context.Context) {
	err := s.buildkit.Prune(ctx, nil, buildkit.PruneAll)
	if err != nil {
		slog.ErrorContext(ctx, "failed to prune buildkit", "error", err)
	}
}

func (s *ServiceImpl) reclaimEnded(ctx context.Context) {
	if err := s.buildpack.ReclaimEnded(ctx); err != nil {
		slog.ErrorContext(ctx, "failed to reclaim resources of ended builds", "error", err)
	}
}

func (s *ServiceImpl) cancelBuild(buildID string) {
	s.statusLock.Lock()
	defer s.statusLock.Unlock()

	if s.state != nil && s.stateCancel != nil && s.state.build.ID == buildID {
		s.stateCancel()
	} else {
		slog.WarnContext(context.Background(), "Skipping cancel build request - a race condition or builder scheduling malfunction?", "build_id", buildID)
	}
}

func (s *ServiceImpl) onRequest(req *pb.BuilderRequest) {
	switch req.Type {
	case pb.BuilderRequest_START_BUILD:
		b := req.Body.(*pb.BuilderRequest_StartBuild).StartBuild
		err := s.startBuild(pbconvert.FromPBStartBuildRequest(b))
		if err != nil {
			slog.ErrorContext(context.Background(), "failed to start build", "error", err)
		}
	case pb.BuilderRequest_CANCEL_BUILD:
		b := req.Body.(*pb.BuilderRequest_CancelBuild).CancelBuild
		s.cancelBuild(b.BuildId)
	default:
		slog.ErrorContext(context.Background(), "unknown builder request type", "value", req.Type)
	}
}
