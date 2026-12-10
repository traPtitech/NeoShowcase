package grpc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/domain/builder"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
	"github.com/traPtitech/neoshowcase/pkg/usecase/logstream"
)

type fakeBuildRepo struct{ domain.BuildRepository }

func (fakeBuildRepo) UpdateBuild(context.Context, domain.GetBuildCondition, domain.UpdateBuildArgs) (int64, error) {
	return 1, nil
}

func (fakeBuildRepo) GetBuild(_ context.Context, id string) (*domain.Build, error) {
	return &domain.Build{ID: id}, nil
}

type fakeAppRepo struct{ domain.ApplicationRepository }

func (fakeAppRepo) GetApplication(_ context.Context, id string) (*domain.Application, error) {
	return &domain.Application{ID: id, Config: domain.ApplicationConfig{BuildConfig: &domain.BuildConfigStaticDockerfile{}}}, nil
}

type fakeEnvRepo struct{ domain.EnvironmentRepository }

func (fakeEnvRepo) GetEnv(context.Context, domain.GetEnvCondition) ([]*domain.Environment, error) {
	return nil, nil
}

type fakeGitRepo struct{ domain.GitRepositoryRepository }

func (fakeGitRepo) GetRepository(_ context.Context, id string) (*domain.Repository, error) {
	return &domain.Repository{ID: id}, nil
}

func newTestControllerBuilderService() *ControllerBuilderService {
	return NewControllerBuilderService(
		logstream.NewService(), nil, builder.ImageConfig{}, nil,
		fakeAppRepo{}, nil, nil, fakeBuildRepo{}, fakeEnvRepo{}, fakeGitRepo{}, nil,
	).(*ControllerBuilderService)
}

// connectTestBuilder connects a builder to svc, and returns the requests it receives.
func connectTestBuilder(t *testing.T, svc *ControllerBuilderService) <-chan *pb.BuilderRequest {
	t.Helper()
	server := connect.NewServer()
	pbconnect.RegisterControllerBuilderServiceHandler(server, svc)
	mux := http.NewServeMux()
	connecthttp.Mount(mux, server)
	srv := httptest.NewUnstartedServer(mux)
	srv.EnableHTTP2 = true
	srv.StartTLS()
	t.Cleanup(srv.Close)

	client := pbconnect.NewControllerBuilderServiceClient(connect.NewClient(connecthttp.NewTransport(srv.Client(), srv.URL)))
	st, err := client.ConnectBuilder(t.Context())
	require.NoError(t, err)
	require.NoError(t, st.SendHeaders())
	t.Cleanup(func() { _ = st.CloseSend() }) // ends the connection, which closing the server waits for

	reqs := make(chan *pb.BuilderRequest, 10)
	go func() {
		for {
			req, err := st.Receive()
			if err != nil {
				return
			}
			reqs <- req
		}
	}()
	return reqs
}

func receive[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Second):
		require.FailNow(t, "timed out waiting for "+what)
		panic("unreachable")
	}
}

func TestConnectBuilder_IdleOnlyAfterRegistered(t *testing.T) {
	t.Parallel()
	svc := newTestControllerBuilderService()
	idle := make(chan struct{}, 1)
	sub, unsub := svc.ListenBuilderIdle()
	defer unsub()
	go func() { // events are dropped unless someone is receiving
		for range sub {
			idle <- struct{}{}
		}
	}()

	// Registration of the builder has to wait, as it does while other builds are being started.
	svc.lock.Lock()
	reqs := connectTestBuilder(t, svc)
	select {
	case <-idle:
		assert.Fail(t, "a builder that is not registered yet, which cannot be given builds, was published as idle")
	case <-time.After(300 * time.Millisecond):
	}
	svc.lock.Unlock()

	receive(t, idle, "the builder to be idle")
	svc.StartBuilds(t.Context(), []string{"build"})
	req := receive(t, reqs, "the build to be started")
	assert.Equal(t, pb.BuilderRequest_START_BUILD, req.Type)
}

func TestConnectBuilder_DoesNotDropSuccessiveRequests(t *testing.T) {
	t.Parallel()
	svc := newTestControllerBuilderService()
	reqs := connectTestBuilder(t, svc)
	require.Eventually(t, func() bool {
		svc.lock.Lock()
		defer svc.lock.Unlock()
		return len(svc.builderConnections) == 1
	}, 5*time.Second, 10*time.Millisecond)

	// The build is canceled while the request to start it may still be being sent.
	svc.StartBuilds(t.Context(), []string{"build"})
	svc.CancelBuild("build")

	assert.Equal(t, pb.BuilderRequest_START_BUILD, receive(t, reqs, "the build to be started").Type)
	assert.Equal(t, pb.BuilderRequest_CANCEL_BUILD, receive(t, reqs, "the build to be canceled").Type)
}
