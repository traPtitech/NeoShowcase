package fakes

import (
	"bytes"
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pbconvert"
	"github.com/traPtitech/neoshowcase/pkg/util/retry"
)

// runtimeImageSize is the size that images built by the fake are said to have.
const runtimeImageSize = 100 * 1000 * 1000

// Build is a build that the fake builder was told to run.
type Build struct {
	ID            string `json:"id"`
	ApplicationID string `json:"applicationId"`
	Commit        string `json:"commit"`

	deployType domain.DeployType
	log        bytes.Buffer
	stream     chan []byte
}

// Builder plays the builder, connecting to the controller like the actual one.
// A build runs until it is told to finish with Finish.
type Builder struct {
	client   domain.ControllerBuilderServiceClient
	response chan *pb.BuilderResponse

	lock    sync.Mutex
	running map[string]*Build
}

func NewBuilder(client domain.ControllerBuilderServiceClient) *Builder {
	return &Builder{
		client:   client,
		response: make(chan *pb.BuilderResponse, 100),
		running:  make(map[string]*Build),
	}
}

// Run keeps the builder connected until ctx is done.
func (b *Builder) Run(ctx context.Context) {
	go b.ping(ctx)
	retry.Do(ctx, func(ctx context.Context) error {
		return b.client.ConnectBuilder(ctx, b.onRequest, b.response)
	}, "connect to controller")
}

// ping keeps the controller from taking a running build for crashed.
func (b *Builder) ping(ctx context.Context) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			for _, build := range b.Running() {
				if err := b.client.PingBuild(ctx, build.ID); err != nil {
					slog.WarnContext(ctx, "failed to ping build", "error", err)
				}
			}
		case <-ctx.Done():
			return
		}
	}
}

func (b *Builder) onRequest(req *pb.BuilderRequest) {
	ctx := context.Background()
	switch req.Type {
	case pb.BuilderRequest_START_BUILD:
		b.start(ctx, pbconvert.FromPBStartBuildRequest(req.GetStartBuild()))
	case pb.BuilderRequest_CANCEL_BUILD:
		if err := b.Finish(ctx, req.GetCancelBuild().BuildId, domain.BuildStatusCanceled, nil); err != nil {
			slog.WarnContext(ctx, "failed to cancel build", "error", err)
		}
	}
}

func (b *Builder) start(ctx context.Context, req *domain.StartBuildRequest) {
	build := &Build{
		ID:            req.Build.ID,
		ApplicationID: req.App.ID,
		Commit:        req.Build.Commit,
		deployType:    req.App.DeployType,
		stream:        make(chan []byte, 100),
	}
	b.lock.Lock()
	b.running[build.ID] = build
	b.lock.Unlock()
	go func() {
		if err := b.client.StreamBuildLog(ctx, build.ID, build.stream); err != nil {
			slog.WarnContext(ctx, "failed to stream build log", "error", err)
		}
	}()
}

// Running returns the builds that have not finished.
func (b *Builder) Running() []*Build {
	b.lock.Lock()
	defer b.lock.Unlock()
	builds := make([]*Build, 0, len(b.running))
	for _, build := range b.running {
		builds = append(builds, build)
	}
	return builds
}

func (b *Builder) WriteLog(id string, text string) error {
	b.lock.Lock()
	defer b.lock.Unlock()
	build, ok := b.running[id]
	if !ok {
		return oops.Errorf("no running build %s", id)
	}
	build.log.WriteString(text)
	build.stream <- []byte(text)
	return nil
}

// Finish ends a build. website is the tar.gz of what a build of a static site made, if any.
func (b *Builder) Finish(ctx context.Context, id string, status domain.BuildStatus, website []byte) error {
	b.lock.Lock()
	build, ok := b.running[id]
	delete(b.running, id)
	b.lock.Unlock()
	if !ok {
		return oops.Errorf("no running build %s", id)
	}

	close(build.stream)
	if err := b.client.SaveBuildLog(ctx, id, build.log.Bytes()); err != nil {
		return err
	}
	if status == domain.BuildStatusSucceeded {
		if err := b.saveResult(ctx, build, website); err != nil {
			return err
		}
	}
	b.response <- &pb.BuilderResponse{
		Type: pb.BuilderResponse_BUILD_SETTLED,
		Body: &pb.BuilderResponse_Settled{Settled: &pb.BuildSettled{
			BuildId: id,
			Status:  pbconvert.BuildStatusMapper.IntoMust(status),
		}},
	}
	return nil
}

func (b *Builder) saveResult(ctx context.Context, build *Build, website []byte) error {
	if build.deployType == domain.DeployTypeRuntime {
		return b.client.SaveRuntimeImage(ctx, build.ID, runtimeImageSize)
	}
	artifact := domain.NewArtifact(build.ID, domain.BuilderStaticArtifactName, int64(len(website)))
	return b.client.SaveArtifact(ctx, artifact, website)
}
