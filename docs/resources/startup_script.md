---
page_title: "onidel_startup_script Resource - terraform-provider-onidel"
description: |-
  Manages an Onidel startup script (cloud-init).
---

# onidel_startup_script (Resource)

Manages an Onidel startup script (cloud-init), attachable to a VM at
provisioning time. Onidel limits accounts to 10 startup scripts per team.

## Example Usage

```terraform
resource "onidel_startup_script" "control_plane_init" {
  name    = "control-plane-init"
  content = file("${path.module}/cloud-init.sh")
}
```

## Schema

### Required

- `name` (String) Script name.
- `content` (String) Script code/commands.

### Optional

- `team_id` (String) Team UUID. Defaults to the account's default team.
- `raw_user_data` (Boolean) When true, content is sent to the instance verbatim as cloud-init user-data instead of being wrapped. Defaults to `false`.

### Read-Only

- `id` (String) Startup script UUID.
- `created` (String) Creation timestamp.
- `updated` (String) Last update timestamp.

## Import

```shell
terraform import onidel_startup_script.control_plane_init <script-uuid>
```
