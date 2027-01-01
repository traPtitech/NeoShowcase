//go:build integration

package gateway

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
)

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
	bin := t.TempDir()
	build := exec.CommandContext(t.Context(), "go", "build", "-o", filepath.Join(bin, "terraform-provider-neoshowcase"), "github.com/traPtitech/neoshowcase/cmd/terraform-provider-neoshowcase")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	config := filepath.Join(bin, "terraform.rc")
	if err := os.WriteFile(config, []byte(fmt.Sprintf(`provider_installation {
  dev_overrides { "traptitech/neoshowcase" = %q }
}`, bin)), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TF_CLI_CONFIG_FILE", config)
	t.Setenv("NEOSHOWCASE_SESSION_COOKIE", testSessionCookie)

	t.Run("repository and dependent application", testRepositoryAndApplication)
	t.Run("import and external deletion", testImportAndExternalDeletion)
	t.Run("SSH key replacement", testUserKeyReplacement)
	t.Run("read-only lookups", testLookups)
}

type terraformCLI struct {
	service *cliService
	dir     string
	mu      sync.Mutex
}

func newTerraformCLI(t *testing.T, fixture string) *terraformCLI {
	t.Helper()
	cli := &terraformCLI{service: &cliService{testAPIService: &testAPIService{testing: t}}, dir: t.TempDir()}
	handler := testHandler(cli.service)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cli.mu.Lock()
		defer cli.mu.Unlock()
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	t.Setenv("NEOSHOWCASE_ENDPOINT", server.URL)
	for _, name := range []string{"provider.tf", fixture} {
		content, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(cli.dir, name), content, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return cli
}

func (cli *terraformCLI) run(t *testing.T, args ...string) []byte {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "terraform", args...)
	cmd.Dir = cli.dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("terraform %v: %v\n%s", args, err, out)
	}
	return out
}

func (cli *terraformCLI) apply(t *testing.T) {
	t.Helper()
	cli.run(t, "apply", "-auto-approve", "-no-color")
	cli.run(t, "plan", "-detailed-exitcode", "-no-color")
}

func testRepositoryAndApplication(t *testing.T) {
	cli := newTerraformCLI(t, "lifecycle.tf")
	service := cli.service
	for _, step := range []struct {
		action, name, secret          string
		passwordVersion, tokenVersion string
	}{
		{"create", "original", "a", "1", "1"},
		{"rotate password", "original", "b", "5", "1"},
		{"rotate token", "original", "c", "5", "8"},
		{"rename without rotation", "renamed", "d", "5", "8"},
	} {
		t.Setenv("TF_VAR_name", step.name)
		t.Setenv("TF_VAR_secret", step.secret)
		t.Setenv("TF_VAR_password_version", step.passwordVersion)
		t.Setenv("TF_VAR_token_version", step.tokenVersion)
		cli.apply(t)
		cli.mu.Lock()
		if service.appCreates != 1 || service.application.GetName() != "app-"+step.name || service.repository.GetName() != "repo-"+step.name {
			t.Errorf("%s: expected an in-place update of the repository and application", step.action)
		}
		cli.mu.Unlock()
		state, err := os.ReadFile(filepath.Join(cli.dir, "terraform.tfstate"))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(state, []byte("test-secret-")) {
			t.Fatal("write-only secret persisted in state")
		}
	}
	// Each step supplies different values. Only a version change should send them again.
	cli.mu.Lock()
	if !slices.Equal(service.secrets, []string{"test-secret-token-a", "test-secret-token-c"}) || service.environmentVariables["TOKEN"] != "test-secret-token-c" {
		t.Error("expected TOKEN writes only on creation and token rotation")
	}
	if !slices.Equal(service.passwords, []string{"test-secret-password-a", "test-secret-password-b"}) {
		t.Error("expected BASIC password writes only on creation and password rotation")
	}
	cli.mu.Unlock()
	cli.run(t, "destroy", "-auto-approve", "-no-color")
	cli.mu.Lock()
	defer cli.mu.Unlock()
	if service.repository != nil || service.application != nil {
		t.Error("destroy left managed resources in the Gateway")
	}
}

func testUserKeyReplacement(t *testing.T) {
	const first = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIALWIALnhPWigJA3njldxcM91PEkQQN231Ow7czCg8zD"
	const second = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAfuCHKVTjquxvt6CM6tdG4SLp1Btn/nOeHHE5UOzRdf"
	cli := newTerraformCLI(t, "user_key.tf")
	for _, step := range []struct{ name, key, wantID string }{
		{"laptop", first, "key-1"},
		{"desktop", first, "key-2"},
		{"desktop", second, "key-3"},
	} {
		t.Setenv("TF_VAR_key_name", step.name)
		t.Setenv("TF_VAR_public_key", step.key)
		cli.apply(t)
		cli.mu.Lock()
		got := cli.service.key
		cli.mu.Unlock()
		if got.GetId() != step.wantID || got.GetName() != step.name || got.GetPublicKey() != step.key {
			t.Errorf("expected %s with the configured name and public key, got %v", step.wantID, got)
		}
	}
	cli.run(t, "destroy", "-auto-approve", "-no-color")
	cli.mu.Lock()
	defer cli.mu.Unlock()
	if cli.service.key != nil {
		t.Error("destroy left SSH key registered")
	}
}

func testLookups(t *testing.T) {
	cli := newTerraformCLI(t, "lookups.tf")
	cli.mu.Lock()
	cli.service.repository = &pb.Repository{Id: "repository-id", AuthMethod: pb.Repository_BASIC, OwnerIds: []string{"provider-user"}}
	cli.service.application = &pb.Application{Id: "application-id", RepositoryId: "repository-id", OwnerIds: []string{"provider-user"}}
	cli.service.builds = []*pb.Build{{Id: "build-id", ApplicationId: "other-app", Status: pb.BuildStatus_BUILDING}}
	cli.mu.Unlock()
	cli.run(t, "plan", "-detailed-exitcode", "-no-color")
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

func testImportAndExternalDeletion(t *testing.T) {
	const repo = "neoshowcase_repository.existing"
	const app = "neoshowcase_application.existing"
	cli := newTerraformCLI(t, "import.tf")
	cli.mu.Lock()
	cli.service.repository = &pb.Repository{
		Id: "existing-repo-id", Name: "existing-repo", Url: "https://example.com/existing.git", OwnerIds: []string{"provider-user"},
	}
	cli.service.application = &pb.Application{
		Id: "existing-app-id", Name: "existing-app", RepositoryId: "existing-repo-id", RefName: "main", OwnerIds: []string{"provider-user"},
		Config: &pb.ApplicationConfig{BuildConfig: &pb.ApplicationConfig_RuntimeBuildpack{
			RuntimeBuildpack: &pb.BuildConfigRuntimeBuildpack{RuntimeConfig: &pb.RuntimeConfig{}},
		}},
	}
	cli.mu.Unlock()

	cli.run(t, "import", "-no-color", repo, "existing-repo-id")
	cli.run(t, "import", "-no-color", app, "existing-app-id")
	cli.run(t, "plan", "-detailed-exitcode", "-no-color")

	cli.mu.Lock()
	cli.service.application = nil
	cli.mu.Unlock()
	cli.run(t, "apply", "-refresh-only", "-auto-approve", "-no-color")
	if got := string(bytes.TrimSpace(cli.run(t, "state", "list"))); got != repo {
		t.Fatalf("expected only the repository in state, got %q", got)
	}

	cli.mu.Lock()
	cli.service.repository = nil
	cli.mu.Unlock()
	cli.run(t, "apply", "-refresh-only", "-auto-approve", "-no-color")
	if got := bytes.TrimSpace(cli.run(t, "state", "list")); len(got) != 0 {
		t.Fatalf("expected empty state, got %q", got)
	}
	cli.apply(t)
}
