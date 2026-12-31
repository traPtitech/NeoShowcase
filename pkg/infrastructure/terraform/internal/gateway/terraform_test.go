//go:build integration

package gateway

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
)

//go:embed testdata/lifecycle.tf
var lifecycleConfig string

type cliService struct {
	*testAPIService
	key        *pb.UserKey
	keyCreates int
	appCreates int
	secrets    []string
	passwords  []string
}

func (s *cliService) CreateApplication(ctx context.Context, req *pb.CreateApplicationRequest) (*pb.Application, error) {
	s.appCreates++
	return s.testAPIService.CreateApplication(ctx, req)
}

func (s *cliService) SetEnvVar(ctx context.Context, req *pb.SetApplicationEnvVarRequest) (*emptypb.Empty, error) {
	s.secrets = append(s.secrets, req.Value)
	return s.testAPIService.SetEnvVar(ctx, req)
}

func (s *cliService) CreateRepository(ctx context.Context, req *pb.CreateRepositoryRequest) (*pb.Repository, error) {
	if basic := req.GetAuth().GetBasic(); basic != nil {
		s.passwords = append(s.passwords, basic.Password)
		s.repository = &pb.Repository{Id: "repository-id", Name: req.Name, Url: req.Url, AuthMethod: pb.Repository_BASIC, OwnerIds: []string{"provider-user"}}
		return s.repository, nil
	}
	return s.testAPIService.CreateRepository(ctx, req)
}

func (s *cliService) UpdateRepository(ctx context.Context, req *pb.UpdateRepositoryRequest) (*emptypb.Empty, error) {
	if req.Auth != nil {
		s.passwords = append(s.passwords, req.GetAuth().GetBasic().GetPassword())
	}
	return s.testAPIService.UpdateRepository(ctx, req)
}

func TestTerraformLifecycle(t *testing.T) {
	service := &cliService{testAPIService: &testAPIService{testing: t}}
	service.builds = []*pb.Build{{Id: "build-id", ApplicationId: "other-app", Status: pb.BuildStatus_BUILDING}}
	handler := testHandler(service)
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()
	dir, bin := t.TempDir(), t.TempDir()
	build := exec.CommandContext(t.Context(), "go", "build", "-o", filepath.Join(bin, "terraform-provider-neoshowcase"), "github.com/traPtitech/neoshowcase/cmd/terraform-provider-neoshowcase")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("terraform.rc", fmt.Sprintf(`provider_installation {
  dev_overrides { "traptitech/neoshowcase" = %q }
}`, bin))
	t.Setenv("TF_CLI_CONFIG_FILE", filepath.Join(dir, "terraform.rc"))
	t.Setenv("NEOSHOWCASE_ENDPOINT", server.URL)
	t.Setenv("NEOSHOWCASE_SESSION_COOKIE", testSessionCookie)
	run := func(args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "terraform", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("terraform %v: %v\n%s", args, err, out)
		}
	}
	write("main.tf", lifecycleConfig)
	for i, version := range []int{1, 2, 2} {
		t.Setenv("TF_VAR_secret_version", fmt.Sprint(version))
		t.Setenv("TF_VAR_step", fmt.Sprint(i+1))
		run("apply", "-auto-approve", "-no-color")
		mu.Lock()
		if service.keyCreates != version || service.key.GetName() != fmt.Sprintf("laptop-%d", version) {
			t.Error("unexpected SSH key replacement")
		}
		if service.appCreates != 1 {
			t.Errorf("expected an in-place update, got %d application creates", service.appCreates)
		}
		if len(service.secrets) != version || service.environmentVariables["TOKEN"] != fmt.Sprintf("test-secret-%d", version) {
			t.Errorf("step %d unexpected TOKEN value or number of writes (%d)", i, len(service.secrets))
		}
		if len(service.passwords) != version || service.passwords[version-1] != fmt.Sprintf("test-secret-password-%d", version) {
			t.Error("unexpected BASIC password or number of writes")
		}
		mu.Unlock()
		state, err := os.ReadFile(filepath.Join(dir, "terraform.tfstate"))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(state, []byte("test-secret-")) {
			t.Fatal("write-only secret persisted in state")
		}
		run("plan", "-detailed-exitcode", "-no-color")
	}
	run("destroy", "-auto-approve", "-no-color")
	mu.Lock()
	defer mu.Unlock()
	if service.repository != nil || service.application != nil || service.key != nil {
		t.Error("destroy left managed resources in the Gateway")
	}
}

func (s *cliService) CreateUserKey(_ context.Context, req *pb.CreateUserKeyRequest) (*pb.UserKey, error) {
	if s.key != nil {
		s.testing.Error("key was not removed before replacement")
	}
	s.keyCreates++
	s.key = &pb.UserKey{Id: fmt.Sprintf("key-%d", s.keyCreates), UserId: "provider-user", Name: req.Name, PublicKey: req.PublicKey}
	return s.key, nil
}

func (s *cliService) GetUserKeys(context.Context, *emptypb.Empty) (*pb.GetUserKeysResponse, error) {
	result := &pb.GetUserKeysResponse{}
	if s.key != nil {
		result.Keys = []*pb.UserKey{s.key}
	}
	return result, nil
}

func (s *cliService) DeleteUserKey(_ context.Context, req *pb.DeleteUserKeyRequest) (*emptypb.Empty, error) {
	if s.key.GetId() != req.KeyId {
		s.testing.Error("unexpected key ID")
	}
	s.key = nil
	return &emptypb.Empty{}, nil
}

func (s *cliService) GetUsers(context.Context, *emptypb.Empty) (*pb.GetUsersResponse, error) {
	return &pb.GetUsersResponse{Users: []*pb.User{{Id: "provider-user", Name: "terraform"}, {Id: "second-user", Name: "owner", Admin: true}}}, nil
}

func (s *cliService) GetRepositoryRefs(_ context.Context, req *pb.RepositoryIdRequest) (*pb.GetRepositoryRefsResponse, error) {
	if req.RepositoryId != s.repository.GetId() {
		s.testing.Error("unexpected repository ID for refs")
	}
	return &pb.GetRepositoryRefsResponse{Refs: []*pb.GitRef{
		{RefName: "refs/heads/main", Commit: "abc123"},
		{RefName: "refs/tags/v1", Commit: "def456"},
	}}, nil
}
