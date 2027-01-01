data "neoshowcase_application" "existing" {
  id = "application-id"
}

output "current_build_id" {
  value = data.neoshowcase_application.existing.current_build_id
}
