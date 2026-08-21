# tfplanstale

Flags a saved Terraform plan whose `.tf` source has changed since the plan
was generated -- the classic "plan in one CI stage, apply in a later,
approval-gated stage" bug, where a commit landing between the two stages
means the applied plan no longer reflects what's actually in the repo.

`tfplanstale` is a standalone, zero-infrastructure CLI: it reads the output
of `terraform show -json <planfile>` (Terraform's own stable, documented
JSON format for external tooling) and a directory of `.tf` files. It does
not invoke Terraform and does not require Terraform to be installed.

## The problem

```
PR opened  -->  terraform plan (stage 1)  -->  saved plan artifact
                                                       |
                                            (manual approval, time passes,
                                             new commits land, rebase, etc.)
                                                       |
                                                       v
                                   terraform apply <planfile>  (stage 2)
```

If the `.tf` source changed between stage 1 and stage 2, the saved plan is
stale. Terraform may apply it anyway -- silently applying a plan that no
longer matches the reviewed source.

See [DETAILS.md](./DETAILS.md) for exactly what tfplanstale checks, how it
differs from Terraform's own "saved plan is stale" error and from
orchestrators like Atlantis/Spacelift, and the trade-offs of its hashing
approach.

## Install

```bash
go install github.com/jay-tank/tfplanstale@latest
```

Or build from source:

```bash
git clone https://github.com/jay-tank/tfplanstale
cd tfplanstale
CGO_ENABLED=0 go build -o tfplanstale .
```

## Usage

```bash
# At plan-generation time (e.g. on PR open):
terraform show -json tfplan.binary > tfplan.json
tfplanstale record tfplan.json ./infra --out tfplanstale-manifest.json
# commit/upload both tfplan.binary and tfplanstale-manifest.json as artifacts

# At apply-time (e.g. after manual approval, in a later pipeline stage):
tfplanstale check tfplanstale-manifest.json ./infra
# exit 0: fresh, safe to apply
# exit 1: TP001, stale -- do not apply, regenerate the plan
terraform apply tfplan.binary
```

JSON output for machine consumption:

```bash
tfplanstale check tfplanstale-manifest.json ./infra --json
```

See [docs/USAGE.md](./docs/USAGE.md) for full CLI reference, exit codes,
and a CI wiring example ([examples/github-actions.yml](./examples/github-actions.yml)).

## Exit codes

| Code | Meaning |
|------|---------|
| 0    | Fresh -- current `.tf` source hash matches the hash recorded at plan-generation time |
| 1    | `TP001` -- stale: source has changed since the plan was recorded |
| 2    | Usage error -- bad arguments, manifest not found/unparseable, or `.tf` directory not found/empty |

## License

MIT, see [LICENSE](./LICENSE).
