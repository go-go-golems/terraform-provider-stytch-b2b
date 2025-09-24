# Log: Testing terraform-provider-stytch-b2b organization resource

## Session metadata
- Date: 2025-09-24
- Operator: Manuel (via Codex CLI)
- Goal: Exercise the new `stytchb2b_organization` resource against the hack environment projects, note behaviour, and document fixes or discoveries.

## Activity log

- 2025-09-24T13:05:09-04:00: Preparing local plugin build
- 2025-09-24T13:05:39-04:00: Built provider binary at bin/terraform-provider-stytch-b2b
- 2025-09-24T13:06:02-04:00: Installed provider binary into ~/.terraform.d/plugins/mento/stytch-b2b/0.1.0/linux_amd64
- 2025-09-24T13:06:35-04:00: terraform init failed because registry has no mento/stytch-b2b; need CLI dev override
- 2025-09-24T13:07:42-04:00: Updated required_providers to local/mento and staged plugin copy into ~/.terraform.d/plugins/local/mento/stytch-b2b/0.1.0/
- 2025-09-24T13:07:50-04:00: Tried CLI dev overrides via TF_CLI_CONFIG_FILE, but init still queries registry. Experimented with local namespace (`local/mento`) and also `-` but Terraform attempted HTTPS to local domain; reverted to mento/stytch-b2b and will try -plugin-dir approach.
- 2025-09-24T13:08:38-04:00: Copied plugin into registry.terraform.io path under ~/.terraform.d/plugins to satisfy version lookup
- 2025-09-24T13:08:49-04:00: terraform init succeeded using -plugin-dir with registry.terraform.io path layout
- 2025-09-24T13:09:12-04:00: terraform plan (test project) shows 2 org creations as expected
- 2025-09-24T13:10:30-04:00: terraform apply failed with provider state mismatches (email_invites, email_allowed_domains, mfa lists). Remote defaults overwrite plan because Create does not send policy fields; need to implement create-time payload for optional policies and normalize empty collection handling (state vs plan).
- 2025-09-24T13:22:05-04:00: Updated resource Create() to forward optional policy fields (auth/email/MFA/OAuth). Rebuilt provider and refreshed local plugin copies.
- 2025-09-24T13:23:18-04:00: terraform plan now detects prior partially-created orgs (tainted) and schedules replacement to switch to new slugs; remote defaults currently show ALL_ALLOWED confirming create payload needs to set policies.
- 2025-09-24T13:24:45-04:00: Apply still failing. Observed provider writing empty lists for optional attrs (allowed_mfa_methods, sso_jit_provisioning_allowed_connections) causing diff vs null; also Stytch rejects email_jit_provisioning = ALL_ALLOWED (API only supports NOT_ALLOWED or RESTRICTED). Need schema validation tweak and state normalization to treat empty slices as null.
- 2025-09-24T13:31:42-04:00: Apply succeeded after schema/map fixes. Created Hack Terraform A2/B2 in test project with expected restricted policies. Verified provider now sends policy values on create and keeps optional lists null unless populated.
- 2025-09-24T13:32:15-04:00: Confirmed idempotent plan (no changes) for test project after fixes.
- 2025-09-24T13:34:02-04:00: Update attempt failed due to ordered list comparisons (allowed_auth_methods order swapped by API). Need to sort list values before persisting to state / issuing requests.
- 2025-09-24T13:41:28-04:00: Added list sorting + null-handling; update to inject extra auth method and domain now applies cleanly and plan is stable.
- 2025-09-24T13:44:10-04:00: Destroyed test organizations to leave hack project clean.
- 2025-09-24T13:46:02-04:00: Re-ran terraform init/plan (no state present) to confirm plan output with clean directory; plan shows two org creations as expected.
- 2025-09-24T13:48:12-04:00: terraform apply succeeded in creating Hack Terraform A2/B2 in test project using final provider bits.
- 2025-09-24T13:48:56-04:00: Verified via `go run go-go-mento/go/cmd/infra/main.go stytch list-orgs` that Hack Terraform A2/B2 exist in the test project with expected metadata.
- 2025-09-24T13:49:20-04:00: Retrieved Hack Terraform A2 via infra CLI (`get-org --slug hack-terraform-a2`) to confirm presence and metadata.
- 2025-09-24T13:50:18-04:00: Cleaned up the hack test project again via `terraform destroy` to leave no residual orgs.
