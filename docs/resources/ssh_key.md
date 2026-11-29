---
page_title: "onidel_ssh_key Resource - terraform-provider-onidel"
description: |-
  Manages an Onidel SSH key.
---

# onidel_ssh_key (Resource)

Manages an Onidel SSH key.

## Example Usage

```terraform
resource "onidel_ssh_key" "default" {
  name       = "deploy-key"
  public_key = file("~/.ssh/id_ed25519.pub")
}
```

## Schema

### Required

- `name` (String) SSH key name.
- `public_key` (String) The public key content, e.g. "ssh-ed25519 AAAA...". Changing this forces recreation.

### Optional

- `team_id` (String) Team UUID. Defaults to the account's default team.

### Read-Only

- `id` (String) SSH key UUID.
- `created` (String) Creation timestamp.

## Import

```shell
terraform import onidel_ssh_key.default <ssh-key-uuid>
```
