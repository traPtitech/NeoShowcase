# neoshowcase_user_key (Resource)

Registers an SSH public key for the authenticated user's access to application containers. Repository deploy keys are managed separately.

## Example usage

```terraform
resource "neoshowcase_user_key" "laptop" {
  name       = "laptop"
  public_key = trimspace(file(pathexpand("~/.ssh/id_ed25519.pub")))
}
```

## Schema

### Required

- `name` (String) Display name of the key.
- `public_key` (String) SSH public key in OpenSSH authorized_keys format. Supply only the public key. Terraform stores this value in state.

Changing either attribute replaces the registered key.

### Read-only

- `id` (String) NeoShowcase key ID.
- `user_id` (String) ID of the user who registered the key.
- `created_at` (String) Registration time in RFC 3339 format.

## Import

Authenticate as the user who registered the SSH key. Use the key ID to import it.

```sh
terraform import neoshowcase_user_key.laptop "$KEY_ID"
```

Keep using the same account for refresh and deletion. The Gateway only lists and deletes keys belonging to the authenticated user.
