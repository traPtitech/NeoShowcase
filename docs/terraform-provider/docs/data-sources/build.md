# neoshowcase_build (Data Source)

Read one build by its build ID. This returns its current status immediately.

```terraform
data "neoshowcase_build" "existing" {
  id = "build-id"
}

output "build_status" {
  value = data.neoshowcase_build.existing.status
}
```

## Required

- `id` (String) NeoShowcase build ID.

## Read-only

Returns `application_id`, `commit`, `status`, `retriable`, `queued_at`, `started_at`, `updated_at` and `finished_at`. Times are RFC 3339 UTC strings or null when unavailable. Status is one of `queued`, `building`, `succeeded`, `failed`, `cancelled` or `skipped`.
