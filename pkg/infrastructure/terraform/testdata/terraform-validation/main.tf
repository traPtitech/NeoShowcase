terraform {
  required_version = ">= 1.11.0"

  required_providers {
    neoshowcase = {
      source = "traptitech/neoshowcase"
    }
  }
}

provider "neoshowcase" {
  endpoint = "http://127.0.0.1:1"
}

data "neoshowcase_current_user" "validation" {}

data "neoshowcase_system_info" "validation" {}

resource "neoshowcase_repository" "public" {
  name = "public"
  url  = "https://example.com/public.git"

  auth = {
    method = "none"
  }

  additional_owner_ids = ["additional-owner"]
}

resource "neoshowcase_repository" "private" {
  name = "private"
  url  = "https://example.com/private.git"

  auth = {
    method              = "basic"
    username            = "git"
    password_wo         = var.repository_password
    password_wo_version = 1
  }
}

resource "neoshowcase_application" "static" {
  name          = "static"
  repository_id = neoshowcase_repository.public.id
  ref_name      = "main"

  build = {
    type          = "static_buildpack"
    artifact_path = "."
    context       = ""
  }

  environment_variables = {
    SITE_TITLE = {
      value_wo         = "NeoShowcase"
      value_wo_version = 1
    }
  }
}

variable "repository_password" {
  type      = string
  sensitive = true
  default   = "validation-only"
}

resource "neoshowcase_user_key" "validation" {
  name       = "example"
  public_key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIALWIALnhPWigJA3njldxcM91PEkQQN231Ow7czCg8zD"
}

data "neoshowcase_user" "owner" {
  name = "example"
}

data "neoshowcase_repository" "existing" {
  id = "repository-id"
}

data "neoshowcase_repository_refs" "remote" {
  repository_id = data.neoshowcase_repository.existing.id
}

data "neoshowcase_application" "existing" {
  id = "application-id"
}

data "neoshowcase_build" "existing" {
  id = "build-id"
}
