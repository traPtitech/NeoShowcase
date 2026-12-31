# neoshowcase_repository (Data Source)

Read a registered Git repository without adopting it into Terraform management.

```terraform
data "neoshowcase_repository" "existing" {
  id = "repository-id"
}

output "clone_url" {
  value = data.neoshowcase_repository.existing.url
}
```

## Required

- `id` (String) NeoShowcase repository ID.

## Read-only

Returns `name`, `url`, `html_url`, `auth_method` (`none`, `basic` or `ssh`) and `owner_ids` (set of strings). Credentials are never returned.
