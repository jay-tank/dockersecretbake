# terraformstatelockgap

A static analyzer for Terraform `backend` configuration blocks that flags a
backend missing state locking — the classic footgun where two concurrent
`terraform apply`/`plan` runs write the same state file at once and corrupt
or silently lose state.

Different backend types (`s3`, `gcs`, `azurerm`, `consul`, `local`, ...)
have very different, and frequently misunderstood, locking stories. This
tool checks each backend block found against the actual, current, verified
locking behavior for its type — see [`DETAILS.md`](DETAILS.md) for the full
backend-by-backend research writeup and sources.

## Install

```sh
go install github.com/jay-tank/terraformstatelockgap@latest
```

Or build from source:

```sh
CGO_ENABLED=0 go build -o terraformstatelockgap .
```

## Usage

```sh
terraformstatelockgap check <tf-dir> [--json]
```

Scans every `*.tf` file directly inside `<tf-dir>` for
`terraform { backend "<type>" { ... } }` blocks and reports any backend
that is genuinely missing state locking.

```sh
$ terraformstatelockgap check ./infra
Found 1 finding(s):

  [TL001] (blocker) main.tf:1: backend "s3"
      backend "s3" has no state locking configured: no "dynamodb_table"
      attribute (the classic DynamoDB-based locking mechanism) and no
      "use_lockfile = true" (S3 native locking via conditional writes,
      available since Terraform 1.9/GA in 1.10+, with dynamodb_table now
      deprecated as of Terraform 1.11+). Without one of these, two
      concurrent "terraform apply"/"plan" runs against this backend can
      write the state file simultaneously and corrupt or silently lose
      state. Add "use_lockfile = true" (preferred on Terraform >= 1.9) or a
      "dynamodb_table" pointing at a DynamoDB table dedicated to state
      locking.
```

See [`docs/USAGE.md`](docs/USAGE.md) for the full rule table, exit codes,
and CI integration examples.

## Scope (v0.1)

- Pragmatic line/regex-based extraction of `terraform { backend "..." { ... } }`
  blocks — not a full HCL parser (matching this workspace's other
  Terraform-adjacent tools). Only the top-level attributes relevant to
  locking are read.
- Verified, backend-specific rules for `s3`, `gcs`, `azurerm`, `consul`,
  and `local`. Other backend types (`remote`, `http`, `kubernetes`, `cos`,
  `pg`, ...) are not flagged in v0.1 — their locking models are not yet
  verified here.

## License

MIT — see [`LICENSE`](LICENSE).
