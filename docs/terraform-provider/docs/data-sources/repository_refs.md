# neoshowcase_repository_refs (Data Source)

Resolve the remote Git references for a registered repository. Prefer full ref names when a tag and a branch share the same short name.

```terraform
data "neoshowcase_repository_refs" "remote" {
  repository_id = "repository-id"
}

output "main_commit" {
  value = data.neoshowcase_repository_refs.remote.refs["refs/heads/main"]
}
```

## Required

- `repository_id` (String) NeoShowcase repository ID.

## Read-only

Returns `refs`, a map of ref names to commit hashes. A repository with no refs returns an empty map. Remote access failures produce a diagnostic.
