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
  id = "repository-id"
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
  id = "application-id"
  lifecycle {
    postcondition {
      condition     = self.repository_id == data.neoshowcase_repository.existing.id && self.current_build_id == null && self.latest_build_status == null && !self.running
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
