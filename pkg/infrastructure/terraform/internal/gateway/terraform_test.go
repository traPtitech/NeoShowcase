//go:build integration

package gateway

import (
	"bytes"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestTerraformLifecycle(t *testing.T) {
	server := httptest.NewServer(testHandler(&testAPIService{testing: t}))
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
	for version := 1; version <= 2; version++ {
		write("main.tf", fmt.Sprintf(`terraform {
 required_providers {
   neoshowcase = {source = "traptitech/neoshowcase"}
 }
}
data "neoshowcase_current_user" "me" {}
resource "neoshowcase_repository" "repo" {
 name = "repo-%[1]d"
 url = "https://example.com/repo.git"
 auth = { method = "none" }
}
resource "neoshowcase_application" "app" {
 name = "app-%[1]d"
 repository_id = neoshowcase_repository.repo.id
 ref_name = "main"
 build = {type = "runtime_buildpack"}
 environment_variables = { TOKEN = {value_wo = "test-secret-%[1]d", value_wo_version = %[1]d} }
}`, version))
		run("apply", "-auto-approve", "-no-color")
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
}
