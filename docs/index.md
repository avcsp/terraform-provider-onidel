---
page_title: "onidel Provider"
description: |-
  Manage Onidel Cloud resources with Terraform.
---

# onidel Provider

Interact with the [Onidel Cloud](https://onidel.com) API.

## Example Usage

```terraform
terraform {
  required_providers {
    onidel = {
      source  = "avcsp/onidel"
      version = "~> 0.1"
    }
  }
}

provider "onidel" {
  api_key = var.onidel_api_key
}
```

## Schema

### Optional

- `api_key` (String, Sensitive) Onidel API token. Falls back to the `ONIDEL_API_KEY` environment variable.
- `base_url` (String) Onidel API base URL. Defaults to `https://api.cloud.onidel.com`.
