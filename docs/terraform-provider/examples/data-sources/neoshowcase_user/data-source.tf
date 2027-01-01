data "neoshowcase_user" "owner" {
  name = "alice"
}

output "owner_id" {
  value = data.neoshowcase_user.owner.id
}
