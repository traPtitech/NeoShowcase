package e2e

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/cgi"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
)

type authenticatedTransport struct{ http.RoundTripper }

func (t authenticatedTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r.Header.Set("X-Showcase-User", "e2e-test")
	return t.RoundTripper.RoundTrip(r)
}

func TestExternalBuilder(t *testing.T) {
	if os.Getenv("EXTERNAL_BUILDER_E2E") != "1" {
		t.Skip("run mise run test:external-builder to start the e2e environment")
	}
	prepareEnvironment(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Minute)
	defer cancel()

	root, err := filepath.Abs("../..")
	require.NoError(t, err)
	repos := t.TempDir()
	name := fmt.Sprintf("e2e-%d", time.Now().UnixNano())
	repo := filepath.Join(repos, name+".git")
	git := func(args ...string) {
		t.Helper()
		cmd := exec.CommandContext(ctx, "git", args...)
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", out)
	}
	work := filepath.Join(repos, "work")
	git("init", "-b", "main", work)
	fixture := filepath.Join(root, "pkg/usecase/builder/testdata/go")
	for _, name := range []string{"Dockerfile", "go.mod", "main.go"} {
		data, err := os.ReadFile(filepath.Join(fixture, name))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(work, name), data, 0644))
	}
	git("-C", work, "add", ".")
	git("-C", work, "-c", "user.name=E2E Test", "-c", "user.email=e2e@example.test", "commit", "-m", "fixture")
	git("clone", "--bare", work, repo)
	git("--git-dir", repo, "config", "uploadpack.allowTipSHA1InWant", "true")

	gitExecPath, err := exec.CommandContext(ctx, "git", "--exec-path").Output()
	require.NoError(t, err)
	handler := &cgi.Handler{
		Path: filepath.Join(strings.TrimSpace(string(gitExecPath)), "git-http-backend"),
		Root: "/",
		Env:  []string{"GIT_PROJECT_ROOT=" + repos, "GIT_HTTP_EXPORT_ALL=1"},
	}
	listener, err := net.Listen("tcp", ":19418")
	require.NoError(t, err)
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close() })

	httpClient := &http.Client{Transport: authenticatedTransport{http.DefaultTransport}}
	client := pbconnect.NewAPIServiceClient(connect.NewClient(connecthttp.NewTransport(httpClient, "http://localhost:18080")))
	registered, err := client.CreateRepository(ctx, &pb.CreateRepositoryRequest{
		Name: name, Url: "http://host.k3d.internal:19418/" + name + ".git",
		Auth: &pb.CreateRepositoryAuth{Auth: &pb.CreateRepositoryAuth_None{None: &emptypb.Empty{}}},
	})
	require.NoError(t, err)
	app, err := client.CreateApplication(ctx, &pb.CreateApplicationRequest{
		Name: name, RepositoryId: registered.Id, RefName: "main", StartOnCreate: true,
		Config: &pb.ApplicationConfig{BuildConfig: &pb.ApplicationConfig_RuntimeDockerfile{
			RuntimeDockerfile: &pb.BuildConfigRuntimeDockerfile{RuntimeConfig: &pb.RuntimeConfig{}, DockerfileName: "Dockerfile"},
		}, AutoShutdown: &pb.AutoShutdownConfig{}},
	})
	require.NoError(t, err)
	for {
		builds, err := client.GetBuilds(ctx, &pb.ApplicationIdRequest{Id: app.Id})
		require.NoError(t, err)
		for _, build := range builds.Builds {
			switch build.Status {
			case pb.BuildStatus_SUCCEEDED:
				require.NotNil(t, build.RuntimeImage, "successful build must have a recorded image")
				require.Positive(t, build.RuntimeImage.Size)
				manifestURL := fmt.Sprintf("http://localhost:15000/v2/ns-apps/%s/manifests/%s", app.Id, build.Id)
				req, err := http.NewRequestWithContext(ctx, http.MethodGet, manifestURL, nil)
				require.NoError(t, err)
				req.Header.Set("Accept", "application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.v2+json")
				resp, err := http.DefaultClient.Do(req)
				require.NoError(t, err)
				defer resp.Body.Close()
				require.Equal(t, http.StatusOK, resp.StatusCode, "built image must be present in the registry")
				return
			case pb.BuildStatus_FAILED, pb.BuildStatus_CANCELLED, pb.BuildStatus_SKIPPED:
				log, logErr := client.GetBuildLog(ctx, &pb.BuildIdRequest{BuildId: build.Id})
				if logErr == nil {
					t.Logf("build log:\n%s", log.Log)
				}
				t.Fatalf("build ended with status %s", build.Status)
			}
		}
		select {
		case <-ctx.Done():
			t.Fatal(fmt.Errorf("waiting for external builder: %w", ctx.Err()))
		case <-time.After(2 * time.Second):
		}
	}
}
