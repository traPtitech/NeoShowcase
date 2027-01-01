data "neoshowcase_repository" "existing" {
  id = "repository-id"
}

output "clone_url" {
  value = data.neoshowcase_repository.existing.url
}
