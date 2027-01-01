variable "name" {
  type = string
}

variable "password_version" {
  type = number
}

variable "token_version" {
  type = number
}

variable "secret" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "neoshowcase_repository" "repo" {
  name = "repo-${var.name}"
  url  = "https://example.com/repo.git"
  auth = {
    method              = "basic"
    username            = "git"
    password_wo         = "test-secret-password-${var.secret}"
    password_wo_version = var.password_version
  }
}

resource "neoshowcase_application" "app" {
  name          = "app-${var.name}"
  repository_id = neoshowcase_repository.repo.id
  ref_name      = "main"
  build         = { type = "runtime_buildpack" }
  environment_variables = {
    TOKEN = {
      value_wo         = "test-secret-token-${var.secret}"
      value_wo_version = var.token_version
    }
  }
}
