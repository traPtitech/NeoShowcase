package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
)

const testSessionCookie = "neoshowcase_session=session-value; other_cookie=other-value"

type testAPIService struct {
	pbconnect.UnimplementedAPIServiceHandler
	testing              *testing.T
	repository           *pb.Repository
	application          *pb.Application
	environmentVariables map[string]string
	builds               []*pb.Build
}

func (s *testAPIService) CreateApplication(_ context.Context, request *pb.CreateApplicationRequest) (*pb.Application, error) {
	s.testing.Helper()
	s.application = &pb.Application{
		Id: "application-id", Name: request.GetName(), RepositoryId: request.GetRepositoryId(),
		RefName: request.GetRefName(), Config: request.GetConfig(), Websites: nil,
		PortPublications: request.GetPortPublications(), Running: request.GetStartOnCreate(), OwnerIds: []string{"provider-user"},
	}
	s.environmentVariables = make(map[string]string)
	return s.application, nil
}

func (s *testAPIService) GetApplication(_ context.Context, request *pb.ApplicationIdRequest) (*pb.Application, error) {
	s.testing.Helper()
	if s.application == nil || request.GetId() != s.application.GetId() {
		return nil, connect.NewError(connect.CodeNotFound, "not found")
	}
	return s.application, nil
}

func (s *testAPIService) UpdateApplication(_ context.Context, request *pb.UpdateApplicationRequest) (*emptypb.Empty, error) {
	s.testing.Helper()
	if s.application == nil || request.GetId() != s.application.GetId() {
		return nil, connect.NewError(connect.CodeNotFound, "not found")
	}
	if request.Name != nil {
		s.application.Name = request.GetName()
	}
	if request.RefName != nil {
		s.application.RefName = request.GetRefName()
	}
	if request.Config != nil {
		s.application.Config = request.GetConfig()
	}
	if request.OwnerIds != nil {
		s.application.OwnerIds = request.GetOwnerIds().GetOwnerIds()
	}
	return &emptypb.Empty{}, nil
}

func (s *testAPIService) DeleteApplication(_ context.Context, request *pb.ApplicationIdRequest) (*emptypb.Empty, error) {
	s.testing.Helper()
	if s.application == nil || request.GetId() != s.application.GetId() {
		return nil, connect.NewError(connect.CodeNotFound, "not found")
	}
	s.application = nil
	s.environmentVariables = nil
	s.builds = nil
	return &emptypb.Empty{}, nil
}

func (s *testAPIService) GetBuilds(_ context.Context, request *pb.ApplicationIdRequest) (*pb.GetBuildsResponse, error) {
	s.testing.Helper()
	if s.application == nil || request.GetId() != s.application.GetId() {
		return nil, connect.NewError(connect.CodeNotFound, "not found")
	}
	return &pb.GetBuildsResponse{Builds: s.builds}, nil
}

func (s *testAPIService) GetBuild(_ context.Context, request *pb.BuildIdRequest) (*pb.Build, error) {
	s.testing.Helper()
	for _, build := range s.builds {
		if build.GetId() == request.GetBuildId() {
			return build, nil
		}
	}
	return nil, connect.NewError(connect.CodeNotFound, "not found")
}

func (s *testAPIService) GetEnvVars(_ context.Context, request *pb.ApplicationIdRequest) (*pb.ApplicationEnvVars, error) {
	s.testing.Helper()
	if s.application == nil || request.GetId() != s.application.GetId() {
		return nil, connect.NewError(connect.CodeNotFound, "not found")
	}
	variables := make([]*pb.ApplicationEnvVar, 0, len(s.environmentVariables))
	for key, value := range s.environmentVariables {
		variables = append(variables, &pb.ApplicationEnvVar{ApplicationId: s.application.GetId(), Key: key, Value: value})
	}
	return &pb.ApplicationEnvVars{Variables: variables}, nil
}

func (s *testAPIService) SetEnvVar(_ context.Context, request *pb.SetApplicationEnvVarRequest) (*emptypb.Empty, error) {
	s.testing.Helper()
	if s.application == nil || request.GetApplicationId() != s.application.GetId() {
		return nil, connect.NewError(connect.CodeNotFound, "not found")
	}
	s.environmentVariables[request.GetKey()] = request.GetValue()
	return &emptypb.Empty{}, nil
}

func (s *testAPIService) DeleteEnvVar(_ context.Context, request *pb.DeleteApplicationEnvVarRequest) (*emptypb.Empty, error) {
	s.testing.Helper()
	if s.application == nil || request.GetApplicationId() != s.application.GetId() {
		return nil, connect.NewError(connect.CodeNotFound, "not found")
	}
	delete(s.environmentVariables, request.GetKey())
	return &emptypb.Empty{}, nil
}

func (s *testAPIService) StartApplication(_ context.Context, request *pb.ApplicationIdRequest) (*emptypb.Empty, error) {
	s.testing.Helper()
	if s.application == nil || request.GetId() != s.application.GetId() {
		return nil, connect.NewError(connect.CodeNotFound, "not found")
	}
	s.application.Running = true
	return &emptypb.Empty{}, nil
}

func (s *testAPIService) StopApplication(_ context.Context, request *pb.ApplicationIdRequest) (*emptypb.Empty, error) {
	s.testing.Helper()
	if s.application == nil || request.GetId() != s.application.GetId() {
		return nil, connect.NewError(connect.CodeNotFound, "not found")
	}
	s.application.Running = false
	return &emptypb.Empty{}, nil
}

func (s *testAPIService) GetMe(ctx context.Context, request *emptypb.Empty) (*pb.User, error) {
	s.testing.Helper()
	info, _ := connect.CallInfoForServerContext(ctx)
	if got, want := info.RequestHeader().Get("Cookie"), testSessionCookie; got != want {
		s.testing.Errorf("Cookie header = %q, want %q", got, want)
	}
	return &pb.User{Id: "provider-user", Name: "terraform"}, nil
}

func (s *testAPIService) CreateRepository(_ context.Context, request *pb.CreateRepositoryRequest) (*pb.Repository, error) {
	s.testing.Helper()
	if request.GetAuth().GetNone() == nil {
		s.testing.Error("create repository auth is not NONE")
	}
	s.repository = &pb.Repository{
		Id:         "repository-id",
		Name:       request.GetName(),
		Url:        request.GetUrl(),
		HtmlUrl:    "https://example.com/repository",
		AuthMethod: pb.Repository_NONE,
		OwnerIds:   []string{"provider-user"},
	}
	return s.repository, nil
}

func (s *testAPIService) GetRepositories(_ context.Context, request *pb.GetRepositoriesRequest) (*pb.GetRepositoriesResponse, error) {
	s.testing.Helper()
	if got, want := request.GetScope(), pb.GetRepositoriesRequest_MINE; got != want {
		s.testing.Errorf("repository scope = %s, want %s", got, want)
	}
	repositories := []*pb.Repository(nil)
	if s.repository != nil {
		repositories = append(repositories, s.repository)
	}
	return &pb.GetRepositoriesResponse{Repositories: repositories}, nil
}

func (s *testAPIService) GetRepository(_ context.Context, request *pb.RepositoryIdRequest) (*pb.Repository, error) {
	s.testing.Helper()
	if s.repository == nil || request.GetRepositoryId() != s.repository.GetId() {
		return nil, connect.NewError(connect.CodeNotFound, "not found")
	}
	return s.repository, nil
}

func (s *testAPIService) UpdateRepository(_ context.Context, request *pb.UpdateRepositoryRequest) (*emptypb.Empty, error) {
	s.testing.Helper()
	if s.repository == nil || request.GetId() != s.repository.GetId() {
		return nil, connect.NewError(connect.CodeNotFound, "not found")
	}
	if request.Name != nil {
		s.repository.Name = request.GetName()
	}
	if request.Url != nil {
		s.repository.Url = request.GetUrl()
	}
	if request.OwnerIds != nil {
		s.repository.OwnerIds = request.GetOwnerIds().GetOwnerIds()
	}
	return &emptypb.Empty{}, nil
}

func (s *testAPIService) DeleteRepository(_ context.Context, request *pb.RepositoryIdRequest) (*emptypb.Empty, error) {
	s.testing.Helper()
	if s.repository == nil || request.GetRepositoryId() != s.repository.GetId() {
		return nil, connect.NewError(connect.CodeNotFound, "not found")
	}
	s.repository = nil
	return &emptypb.Empty{}, nil
}

func TestClientGetMe(t *testing.T) {
	t.Parallel()

	handler := testHandler(&testAPIService{testing: t})
	mux := httptest.NewServer(handler)
	t.Cleanup(mux.Close)

	client, err := NewClient(Options{
		Endpoint:      mux.URL + "/",
		SessionCookie: testSessionCookie,
		HTTPClient:    mux.Client(),
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	user, err := client.GetMe(context.Background(), &emptypb.Empty{})
	if err != nil {
		t.Fatalf("GetMe() error = %v", err)
	}
	if got, want := user.GetId(), "provider-user"; got != want {
		t.Fatalf("user ID = %q, want %q", got, want)
	}
}

func TestNewClientRequiresSessionCookie(t *testing.T) {
	t.Parallel()

	_, err := NewClient(Options{Endpoint: "https://ns.trap.jp"})
	if err == nil {
		t.Fatal("NewClient() error = nil, want missing session cookie error")
	}
}

func TestNewClientRejectsSessionCookieWithNewline(t *testing.T) {
	t.Parallel()

	_, err := NewClient(Options{
		Endpoint:      "https://ns.trap.jp",
		SessionCookie: "session=value\r\nX-Showcase-User: attacker",
	})
	if err == nil {
		t.Fatal("NewClient() error = nil, want invalid session cookie error")
	}
}

func TestClientRepositoryLifecycle(t *testing.T) {
	t.Parallel()

	service := &testAPIService{testing: t}
	handler := testHandler(service)
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := NewClient(Options{
		Endpoint:      server.URL,
		SessionCookie: testSessionCookie,
		HTTPClient:    server.Client(),
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	created, err := client.CreateRepository(context.Background(), &pb.CreateRepositoryRequest{
		Name: "repository",
		Url:  "https://example.com/repository.git",
		Auth: &pb.CreateRepositoryAuth{Auth: &pb.CreateRepositoryAuth_None{None: &emptypb.Empty{}}},
	})
	if err != nil {
		t.Fatalf("CreateRepository() error = %v", err)
	}
	if got, want := created.GetId(), "repository-id"; got != want {
		t.Fatalf("repository ID = %q, want %q", got, want)
	}
	found, err := GetOwnedRepositoryByURL(context.Background(), client, created.GetUrl())
	if err != nil {
		t.Fatalf("GetOwnedRepositoryByURL() error = %v", err)
	}
	if found.GetId() != created.GetId() {
		t.Fatalf("found repository ID = %q, want %q", found.GetId(), created.GetId())
	}
	notFound, err := GetOwnedRepositoryByURL(context.Background(), client, "https://example.com/missing.git")
	if err != nil {
		t.Fatalf("GetOwnedRepositoryByURL() missing error = %v", err)
	}
	if notFound != nil {
		t.Fatalf("GetOwnedRepositoryByURL() missing = %#v, want nil", notFound)
	}

	name := "renamed"
	if _, err := client.UpdateRepository(context.Background(), &pb.UpdateRepositoryRequest{
		Id:   created.GetId(),
		Name: &name,
		OwnerIds: &pb.UpdateRepositoryRequest_UpdateOwners{
			OwnerIds: []string{"additional-user", "provider-user"},
		},
	}); err != nil {
		t.Fatalf("UpdateRepository() error = %v", err)
	}

	repository, err := client.GetRepository(context.Background(), &pb.RepositoryIdRequest{RepositoryId: created.GetId()})
	if err != nil {
		t.Fatalf("GetRepository() error = %v", err)
	}
	if got, want := repository.GetName(), name; got != want {
		t.Errorf("repository name = %q, want %q", got, want)
	}
	if got, want := len(repository.GetOwnerIds()), 2; got != want {
		t.Errorf("owner count = %d, want %d", got, want)
	}

	if _, err := client.DeleteRepository(context.Background(), &pb.RepositoryIdRequest{RepositoryId: created.GetId()}); err != nil {
		t.Fatalf("DeleteRepository() error = %v", err)
	}
	_, err = client.GetRepository(context.Background(), &pb.RepositoryIdRequest{RepositoryId: created.GetId()})
	if !IsNotFound(err) {
		t.Fatalf("GetRepository() after deletion error = %v, want not found", err)
	}
}

func TestClientApplicationLifecycle(t *testing.T) {
	t.Parallel()

	service := &testAPIService{testing: t}
	handler := testHandler(service)
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := NewClient(Options{Endpoint: server.URL, SessionCookie: testSessionCookie, HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	created, err := client.CreateApplication(context.Background(), &pb.CreateApplicationRequest{
		Name: "application", RepositoryId: "repository-id", RefName: "main",
		Config: &pb.ApplicationConfig{BuildConfig: &pb.ApplicationConfig_StaticBuildpack{StaticBuildpack: &pb.BuildConfigStaticBuildpack{StaticConfig: &pb.StaticConfig{ArtifactPath: "."}}}},
	})
	if err != nil {
		t.Fatalf("CreateApplication() error = %v", err)
	}
	name := "renamed"
	if _, err := client.UpdateApplication(context.Background(), &pb.UpdateApplicationRequest{Id: created.GetId(), Name: &name}); err != nil {
		t.Fatalf("UpdateApplication() error = %v", err)
	}
	if _, err := client.SetEnvVar(context.Background(), &pb.SetApplicationEnvVarRequest{ApplicationId: created.GetId(), Key: "TOKEN", Value: "secret"}); err != nil {
		t.Fatalf("SetEnvVar() error = %v", err)
	}
	variables, err := client.GetEnvVars(context.Background(), &pb.ApplicationIdRequest{Id: created.GetId()})
	if err != nil || len(variables.GetVariables()) != 1 || variables.GetVariables()[0].GetKey() != "TOKEN" {
		t.Fatalf("GetEnvVars() = %#v, %v", variables, err)
	}
	if _, err := client.StartApplication(context.Background(), &pb.ApplicationIdRequest{Id: created.GetId()}); err != nil {
		t.Fatalf("StartApplication() error = %v", err)
	}
	application, err := client.GetApplication(context.Background(), &pb.ApplicationIdRequest{Id: created.GetId()})
	if err != nil || !application.GetRunning() || application.GetName() != name {
		t.Fatalf("GetApplication() = %#v, %v", application, err)
	}
	service.builds = []*pb.Build{{Id: "build-id", ApplicationId: created.GetId(), Status: pb.BuildStatus_SUCCEEDED}}
	builds, err := client.GetBuilds(context.Background(), &pb.ApplicationIdRequest{Id: created.GetId()})
	if err != nil || len(builds.GetBuilds()) != 1 || builds.GetBuilds()[0].GetId() != "build-id" {
		t.Fatalf("GetBuilds() = %#v, %v", builds, err)
	}
	build, err := client.GetBuild(context.Background(), &pb.BuildIdRequest{BuildId: builds.GetBuilds()[0].GetId()})
	if err != nil || build.GetStatus() != pb.BuildStatus_SUCCEEDED {
		t.Fatalf("GetBuild() = %#v, %v", build, err)
	}
	if _, err := client.StopApplication(context.Background(), &pb.ApplicationIdRequest{Id: created.GetId()}); err != nil {
		t.Fatalf("StopApplication() error = %v", err)
	}
	if _, err := client.DeleteEnvVar(context.Background(), &pb.DeleteApplicationEnvVarRequest{ApplicationId: created.GetId(), Key: "TOKEN"}); err != nil {
		t.Fatalf("DeleteEnvVar() error = %v", err)
	}
	if _, err := client.DeleteApplication(context.Background(), &pb.ApplicationIdRequest{Id: created.GetId()}); err != nil {
		t.Fatalf("DeleteApplication() error = %v", err)
	}
	_, err = client.GetApplication(context.Background(), &pb.ApplicationIdRequest{Id: created.GetId()})
	if !IsNotFound(err) {
		t.Fatalf("GetApplication() after deletion error = %v, want not found", err)
	}
}

func testHandler(service pbconnect.APIServiceHandler) http.Handler {
	mux := http.NewServeMux()
	server := connect.NewServer()
	pbconnect.RegisterAPIServiceHandler(server, service)
	connecthttp.Mount(mux, server)
	return mux
}

func TestClientDoesNotForwardSessionOnRedirect(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("followed redirect with session credentials")
	}))
	defer target.Close()
	gateway := httptest.NewServer(http.RedirectHandler(target.URL, http.StatusTemporaryRedirect))
	defer gateway.Close()
	client, err := NewClient(Options{Endpoint: gateway.URL, SessionCookie: testSessionCookie})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.GetMe(t.Context(), &emptypb.Empty{}); err == nil {
		t.Fatal("expected redirect error")
	}
}
