# Terraform Provider for Stytch B2B Auth

This repository contains an experimental Terraform provider that targets Stytch's B2B Auth API. The scope is intentionally narrow: today we only manage organizations (resource + data sources) so that project-level secrets stay isolated from the Management API provider.

> **Status:** Local-only development provider. Everything below assumes you are running this repository directly rather than installing from the Terraform Registry.

## Features

- `stytchb2b_organization` resource with full CRUD + import.
- `stytchb2b_organization` data source (lookup by ID or slug).
- `stytchb2b_organizations` data source (paginated list).
- Opinionated secret handling: resource-level `project_secret` is write-only and scrubbed from state; provider-level secrets fall back to environment variables; logs are masked via `tflog`.

## Requirements

- Go 1.24+
- Terraform CLI 1.5+
- Stytch test/live project secrets (`STYTCH_B2B_TEST_SECRET`, `STYTCH_B2B_LIVE_SECRET`).

## Quickstart

1. **Build the provider**

   ```bash
   GOWORK=off go build -o bin/terraform-provider-stytch-b2b
   ```

2. **Install into the Terraform plugin cache**

   Terraform expects a registry-style layout even for development:

   ```bash
    mkdir -p ~/.terraform.d/plugins/registry.terraform.io/mento/stytch-b2b/0.1.0/linux_amd64
    cp bin/terraform-provider-stytch-b2b ~/.terraform.d/plugins/registry.terraform.io/mento/stytch-b2b/0.1.0/linux_amd64/terraform-provider-stytch-b2b
   ```

   (Optional) keep a second copy under `~/.terraform.d/plugins/local/mento/stytch-b2b/...` if you also test with `dev_overrides`.

3. **Wire secrets**

   ```bash
   export STYTCH_B2B_TEST_SECRET=secret-test-...
   export STYTCH_B2B_LIVE_SECRET=secret-live-...
   ```

4. **Author Terraform configuration** – use the snippet below (or reference `hack-env/main.tf`).

   ```hcl
   terraform {
     required_providers {
       stytchb2b = {
         source  = "mento/stytch-b2b"
         version = "0.1.0"
       }
     }
   }

   provider "stytchb2b" {}

   resource "stytchb2b_organization" "example" {
     project_id = var.project_id
     name       = "Example Org"
     slug       = "example"

     auth_methods           = "RESTRICTED"
     allowed_auth_methods   = ["google_oauth", "sso"]
     email_invites          = "RESTRICTED"
     email_jit_provisioning = "RESTRICTED"
     email_allowed_domains  = ["example.com"]

     allow_destroy = false
   }

   variable "project_id" {
     description = "Target Stytch project ID"
     type        = string
   }
   ```

5. **Run Terraform**

   ```bash
   terraform init -plugin-dir "$HOME/.terraform.d/plugins"
   terraform apply -var project_id=project-test-...
   ```

## Secret precedence

`project_secret` (resource attribute) → provider `b2b_live_secret` / `b2b_test_secret` → environment variables. The provider automatically picks the live vs test secret by inspecting the prefix on `project_id` (`project-live-` vs `project-test-`). All secrets are stripped from state before it is persisted.

## Diff normalization

Several policy collections become irrelevant when their governing enum is not `RESTRICTED`. The provider clears those collections to `null` on both Create/Update and Read, which prevents plan churn. Collections are sorted before being sent to Stytch or written back to state so that API reordering does not cause diffs.

## Data sources

- `stytchb2b_organization` – fetch by `organization_id` or `slug`.
- `stytchb2b_organizations` – list all orgs in a project (cursor handling under the hood).

Both accept `project_secret` if you need to override the provider-level secret for a specific call.

## Development and testing

- `GOWORK=off go build ./...` compiles the provider.
- `hack-env/` contains a ready-made Terraform workspace for manual verification.
- `ttmp/2025-09-24/01-log-of-my-work-testing-and-fixing-the-initial-b2b-org-resource.md` documents the full manual testing flow (init → apply → update → destroy) plus validation via the `infra` CLI.

### Validating with `infra`

```bash
go run ./go-go-mento/go/cmd/infra/main.go stytch list-orgs \
  --project-id project-test-... --secret $STYTCH_B2B_TEST_SECRET --output table

go run ./go-go-mento/go/cmd/infra/main.go stytch get-org \
  --project-id project-test-... --secret $STYTCH_B2B_TEST_SECRET --slug hack-terraform-a2 --output json
```

More CLI docs: `go-go-mento/go/cmd/infra/doc/01-stytch-organizations.md`.

## Troubleshooting

- **Provider not found:** ensure the binary is in `~/.terraform.d/plugins/registry.terraform.io/mento/stytch-b2b/0.1.0/linux_amd64/` and use `-plugin-dir` or a matching `cli.tfrc`.
- **Checksum mismatch after rebuilding:** delete `.terraform.lock.hcl` and re-run `terraform init -plugin-dir ...`.
- **`ALL_ALLOWED` errors for email JIT:** Stytch only accepts `RESTRICTED` or `NOT_ALLOWED`. Update the configuration accordingly.
- **List order diffs:** provider sorts lists/maps; if you still see diffs, ensure upstream inputs are deterministic.

## Project layout

- `internal/provider/` – provider implementation (resource, data sources, shared helpers).
- `hack-env/` – Terraform workspace used during manual testing.
- `ttmp/` – time-stamped scratch logs that capture verification sessions.
- `go-go-mento/` – companion CLI used for validation against Stytch APIs.

## Import examples

```
terraform import stytchb2b_organization.example "project-live-123,organization-live-456"
terraform import stytchb2b_organization.example "project-live-123,org-slug"
```

## Roadmap snapshot

- Additional B2B resources (members, connections, etc.) once the organization surface stabilises.
- Acceptance testing harness tied to a disposable Stytch project.
- Automation for publishing development binaries (currently manual copy).
