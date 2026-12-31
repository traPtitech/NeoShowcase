terraform {
  required_providers {
    neoshowcase = { source = "traptitech/neoshowcase" }
  }
}

data "neoshowcase_current_user" "me" {}
data "neoshowcase_user" "owner" {
  name = "owner"
  lifecycle {
    postcondition {
      condition     = self.id == "second-user" && self.admin
      error_message = "Incorrect username resolution."
    }
  }
}

data "neoshowcase_repository" "existing" {
  id         = neoshowcase_repository.repo.id
  depends_on = [neoshowcase_repository.repo]
  lifecycle {
    postcondition {
      condition     = self.auth_method == "basic" && contains(self.owner_ids, data.neoshowcase_current_user.me.id)
      error_message = "Incorrect repository metadata."
    }
  }
}

data "neoshowcase_repository_refs" "remote" {
  repository_id = data.neoshowcase_repository.existing.id
  lifecycle {
    postcondition {
      condition     = self.refs["refs/heads/main"] == "abc123" && self.refs["refs/tags/v1"] == "def456"
      error_message = "Expected a branch and a tag."
    }
  }
}

data "neoshowcase_application" "existing" {
  id = neoshowcase_application.app.id
  lifecycle {
    postcondition {
      condition     = self.repository_id == neoshowcase_repository.repo.id && self.current_build_id == null && self.latest_build_status == null && !self.running
      error_message = "Expected a stopped application with no builds."
    }
  }
}

data "neoshowcase_build" "existing" {
  id = "build-id"
  lifecycle {
    postcondition {
      condition     = self.status == "building" && self.finished_at == null && self.application_id == "other-app"
      error_message = "Expected an unfinished build."
    }
  }
}

resource "neoshowcase_user_key" "access" {
  name       = "laptop-${var.secret_version}"
  public_key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIALWIALnhPWigJA3njldxcM91PEkQQN231Ow7czCg8zD"
}

resource "neoshowcase_repository" "repo" {
  name = "repo-${var.step}"
  url  = "https://example.com/repo.git"
  auth = { method = "basic", username = "git", password_wo = "test-secret-password-${var.step}", password_wo_version = var.secret_version }
}

resource "neoshowcase_application" "app" {
  name                  = "app-${var.step}"
  repository_id         = neoshowcase_repository.repo.id
  ref_name              = "main"
  build                 = { type = "runtime_buildpack" }
  environment_variables = { TOKEN = { value_wo = "test-secret-${var.step}", value_wo_version = var.secret_version } }
}

variable "secret_version" {
  type = number
}

variable "step" {
  type = number
}
