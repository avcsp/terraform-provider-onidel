---
page_title: "onidel_vpc Resource - terraform-provider-onidel"
description: |-
  Manages an Onidel VPC.
---

# onidel_vpc (Resource)

Manages an Onidel VPC.

## Example Usage

```terraform
resource "onidel_vpc" "prod" {
  location       = "singapore"
  name           = "prod-vpc"
  description    = "Production VPC"
  v4_subnet      = "10.10.0.0"
  v4_subnet_mask = "16"
}
```

## Schema

### Required

- `location` (String) Onidel location slug, e.g. "singapore". Changing this forces recreation.
- `name` (String) VPC name (max 200 chars).
- `description` (String) VPC description (max 200 chars).
- `v4_subnet` (String) IPv4 subnet base, e.g. "10.0.0.0". Changing this forces recreation.
- `v4_subnet_mask` (String) IPv4 subnet mask, e.g. "24". Changing this forces recreation.

### Optional

- `team_id` (String) Team UUID. Defaults to the account's default team.

### Read-Only

- `id` (String) VPC UUID.
- `status` (String) VPC status (active, building, deleting).
- `owner_team_id` (String) Owning team UUID.
- `attached_vms_count` (Number) Number of VMs attached to this VPC.

## Import

```shell
terraform import onidel_vpc.prod <vpc-uuid>
```
