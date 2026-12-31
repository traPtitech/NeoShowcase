data "neoshowcase_build" "existing" {
  id = "build-id"
}

output "build_status" {
  value = data.neoshowcase_build.existing.status
}
