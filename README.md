# Terraform Provider for Stytch B2B Auth

This provider manages Stytch B2B organizations using the Stytch Go SDK. It intentionally scopes itself to B2B Auth APIs and keeps secrets isolated from the management provider.

## Provider configuration

```hcl
terraform {
  required_providers {
    stytchb2b = {
      source  = "mento/stytch-b2b"
      version = ">= 0.1.0"
    }
  }
}

provider "stytchb2b" {
  b2b_live_secret = var.stytch_b2b_live_secret  # or STYTCH_B2B_LIVE_SECRET
  b2b_test_secret = var.stytch_b2b_test_secret  # or STYTCH_B2B_TEST_SECRET
}
```

## Resource: `stytchb2b_organization`

```hcl
resource "stytchb2b_organization" "example" {
  project_id = var.project_id
  name       = "Example Org"
  slug       = "example"

  auth_methods           = "RESTRICTED"
  allowed_auth_methods   = ["google_oauth"]
  email_invites          = "RESTRICTED"
  email_jit_provisioning = "RESTRICTED"
  email_allowed_domains  = ["example.com"]

  allow_destroy = false
}
```

### Import

```
terraform import stytchb2b_organization.example "project-live-123,organization-live-456"
terraform import stytchb2b_organization.example "project-live-123,org-slug"
```

## Data sources

- `stytchb2b_organization` – look up a single organization by ID or slug.
- `stytchb2b_organizations` – list organizations in a project.

Both data sources accept an optional `project_secret` attribute that overrides provider-level secrets.
