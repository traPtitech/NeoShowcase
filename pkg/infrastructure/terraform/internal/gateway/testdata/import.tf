resource "neoshowcase_repository" "existing" {
  name = "existing-repo"
  url  = "https://example.com/existing.git"
  auth = { method = "none" }
}

resource "neoshowcase_application" "existing" {
  name          = "existing-app"
  repository_id = neoshowcase_repository.existing.id
  ref_name      = "main"
  build         = { type = "runtime_buildpack" }
}
