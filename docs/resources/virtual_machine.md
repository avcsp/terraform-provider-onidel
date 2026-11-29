---
page_title: "onidel_virtual_machine Resource - terraform-provider-onidel"
description: |-
  Manages an Onidel virtual machine.
---

# onidel_virtual_machine (Resource)

Manages an Onidel virtual machine. Only `name` can be changed in place;
every other attribute forces replacement (destroy + recreate).

~> **Unverified against the live API.** Unlike this provider's other
resources, `onidel_virtual_machine` has not yet been exercised against a
real VM create/delete cycle. Expect to find and fix shape mismatches on
first use.

## Example Usage

```terraform
resource "onidel_virtual_machine" "control_plane" {
  name          = "control-plane"
  payment_cycle = "hourly"
  instance_type = "b66148d9-5a8a-4fb7-b5e6-13133f3ba2b6" # voc-s
  location      = "Singapore"
  cpu           = 1
  ram           = 2048
  disk          = 10240
  os            = 20 # Debian 13 x64

  ssh_keys          = [onidel_ssh_key.shyamin.id]
  vpcs              = [onidel_vpc.primary.id]
  firewall_group_id = onidel_firewall_group.control_plane.id
  startup_script_id = onidel_startup_script.control_plane_init.id
}
```

## Schema

### Required

- `name` (String) VM hostname.
- `payment_cycle` (String) One of "hourly", "monthly", "quarterly", "semiannually", "annually", "biennially", "triennially". Changing this forces replacement.
- `instance_type` (String) Instance type UUID (see the Onidel `instance_type` API). Changing this forces replacement.
- `location` (String) Onidel location, e.g. "Singapore". Changing this forces replacement.
- `cpu` (Number) CPU cores. Changing this forces replacement.
- `ram` (Number) Memory in MB. Changing this forces replacement.
- `disk` (Number) Storage in GB. Changing this forces replacement.
- `os` (Number) OS template ID (see the Onidel `os_templates` API). Changing this forces replacement.

### Optional

- `team_id` (String) Team UUID. Defaults to the account's default team.
- `ssh_keys` (List of String) SSH key UUIDs to authorize on the VM. Changing this forces replacement.
- `vpcs` (List of String) VPC UUIDs to attach the VM to for private networking. Changing this forces replacement.
- `firewall_group_id` (String) Firewall group UUID. Changing this forces replacement.
- `startup_script_id` (String) Startup script UUID to run on first boot. Changing this forces replacement.

### Read-Only

- `id` (String) VM UUID.
- `public_ipv4` (String) VM's public IPv4 address.
- `public_ipv6` (String) VM's public IPv6 address.
- `private_ip` (String) VM's private IP within the first attached VPC, if any. Empty if the VM isn't attached to a VPC. Looked up via the VPC's `attached_vms` list since the VM API itself doesn't expose it.
- `status` (String) VM status.

## Import

```shell
terraform import onidel_virtual_machine.control_plane <vm-uuid>
```
