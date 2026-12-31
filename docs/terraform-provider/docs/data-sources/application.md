# neoshowcase_application (Data Source)

Read deployment metadata for an existing application. Reading this data source does not retrieve environment variables.

```terraform
data "neoshowcase_application" "existing" {
  id = "application-id"
}

output "current_build_id" {
  value = data.neoshowcase_application.existing.current_build_id
}
```

## Required

- `id` (String) NeoShowcase application ID.

## Read-only

Returns `name`, `repository_id`, `ref_name`, `commit`, `deploy_type`, `running`, `container_state`, `owner_ids`, `current_build_id` and `latest_build_status`. The last two fields are null when unavailable. Enum values are lowercase.
