variable "key_name" {
  type = string
}

variable "public_key" {
  type = string
}

resource "neoshowcase_user_key" "access" {
  name       = var.key_name
  public_key = var.public_key
}
