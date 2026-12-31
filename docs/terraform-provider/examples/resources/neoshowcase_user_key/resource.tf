resource "neoshowcase_user_key" "laptop" {
  name       = "laptop"
  public_key = trimspace(file(pathexpand("~/.ssh/id_ed25519.pub")))
}
