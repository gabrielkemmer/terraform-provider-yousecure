---
page_title: "yousecure Provider"
description: |-
  Official Terraform Provider for Host You Secure (Cloud Firewall, Managed DBaaS, Private VPC, and S3 IAM).
---

# You Secure Provider

Manage your Host You Secure infrastructure in Brazil (Cloud Firewall, Managed Databases, Private VPCs, and S3 IAM sub-keys) as code.

## Example Usage

```hcl
terraform {
  required_providers {
    yousecure = {
      source  = "gabrielkemmer/yousecure"
      version = "~> 0.1.0"
    }
  }
}

provider "yousecure" {
  # Configure via YOUSECURES_TOKEN=ysk_cloud_...
}
```

## Schema

- `token` (String, Sensitive, Optional): Cloud API v1 Bearer token (`ysk_cloud_...`). Can also be set via `YOUSECURES_TOKEN`.
- `base_url` (String, Optional): API base URL (defaults to `https://yousecure.io`).
