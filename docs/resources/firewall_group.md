---
page_title: "onidel_firewall_group Resource - terraform-provider-onidel"
description: |-
  Manages an Onidel firewall group.
---

# onidel_firewall_group (Resource)

Manages an Onidel firewall group.

~> **Known API issue:** Onidel's firewall group create/delete endpoints
have been observed to return misleading HTTP status codes (e.g. 401 on a
POST that actually created the group, 404 on a DELETE that actually
removed it). This provider works around it by re-verifying actual state
via GET/list before treating those calls as failed, but a genuinely
failed create may look identical from the API's perspective — double
check actual state if `apply` reports an error here.

## Example Usage

```terraform
resource "onidel_firewall_group" "control_plane" {
  description = "control-plane"
}
```

## Schema

### Required

- `description` (String) Firewall group description (max 255 chars).

### Optional

- `team_id` (String) Team UUID. Defaults to the account's default team.

### Read-Only

- `id` (String) Firewall group UUID.
- `created` (String) Creation timestamp.
- `updated` (String) Last update timestamp.
- `instance_count` (Number) Number of VMs using this group.
- `rule_count` (Number) Number of rules attached to this group.

## Import

```shell
terraform import onidel_firewall_group.control_plane <firewall-group-uuid>
```
