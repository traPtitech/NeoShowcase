data "neoshowcase_repository_refs" "remote" {
  repository_id = "repository-id"
}

output "main_commit" {
  value = data.neoshowcase_repository_refs.remote.refs["refs/heads/main"]
}
