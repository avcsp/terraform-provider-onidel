---
page_title: "onidel_firewall_rule Resource - terraform-provider-onidel"
description: |-
  Manages an Onidel firewall rule.
---

# onidel_firewall_rule (Resource)

Manages an Onidel firewall rule within a firewall group. Onidel has no
update endpoint for rules, so any attribute change forces replacement
(delete + recreate).

## Example Usage

```terraform
resource "onidel_firewall_rule" "allow_https" {
  firewall_group_id = onidel_firewall_group.control_plane.id
  protocol           = "tcp"
  port               = "443"
  subnet             = "0.0.0.0"
  subnet_size        = 0
  description        = "Allow HTTPS"
}
```

## Schema

### Required

- `firewall_group_id` (String) UUID of the firewall group this rule belongs to. Changing this forces replacement.
- `protocol` (String) One of "tcp", "udp", "icmp", "ipv6-icmp". Changing this forces replacement.
- `subnet` (String) IP, CIDR base, or "list:{ip_list_id}". Changing this forces replacement.
- `subnet_size` (Number) CIDR prefix length. Changing this forces replacement.

### Optional

- `team_id` (String) Team UUID. Changing this forces replacement.
- `port` (String) Single port or range, e.g. "443" or "8000:9000". Not used for ICMP. Changing this forces replacement.
- `description` (String) Rule description. Changing this forces replacement.

### Read-Only

- `id` (String) Firewall rule UUID.
- `ip_type` (String) IP type (e.g. "v4").
- `action` (String) Rule action (e.g. "allow").

## Import

```shell
terraform import onidel_firewall_rule.allow_https <firewall-group-uuid>/<rule-uuid>
```
