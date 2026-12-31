# neoshowcase_user (Data Source)

Find a user by exact, case-sensitive name. The lookup fails if no user matches or more than one user matches.

```terraform
data "neoshowcase_user" "owner" {
  name = "alice"
}

output "owner_id" {
  value = data.neoshowcase_user.owner.id
}
```

## Required

- `name` (String) NeoShowcase user name.

## Read-only

Returns `id`, `admin` and `avatar_url`.
