# Usage

## Commands

### `tfplanstale record <planfile.json> <tf-dir> --out <manifest.json>`

Run this at **plan-generation time**, in the same pipeline stage that
produces the Terraform plan.

- `<planfile.json>`: the output of `terraform show -json <planfile>`
  (a file, not the raw binary plan). tfplanstale does not invoke
  Terraform itself -- you generate this file yourself:

  ```bash
  terraform plan -out=tfplan.binary
  terraform show -json tfplan.binary > tfplan.json
  ```

- `<tf-dir>`: the directory containing the `.tf` files that were used to
  generate the plan (the current, on-disk source at plan time).
- `--out <manifest.json>`: where to write the sidecar manifest file. This
  file is what `check` reads later -- save/upload it as a build artifact
  alongside your saved plan file.

Exit codes: `0` on success, `2` on usage error (plan file not found or
not valid `terraform show -json` output, `.tf` directory not found or
empty).

Example:

```bash
$ tfplanstale record tfplan.json ./infra --out tfplanstale-manifest.json
recorded manifest tfplanstale-manifest.json (tf source hash sha256:5a836a8a...)
```

### `tfplanstale check <manifest.json> <tf-dir> [--json]`

Run this at **apply-time**, immediately before `terraform apply
<planfile>`, in a later pipeline stage than `record` (possibly after a
manual approval gate, possibly hours or days later).

- `<manifest.json>`: the manifest file written by `record`.
- `<tf-dir>`: the directory containing the CURRENT `.tf` files, as they
  exist right now, at apply time.
- `--json`: emit a machine-readable JSON report instead of the default
  human-readable text.

Exit codes:

- `0`: fresh -- current `.tf` source hash matches the recorded hash. Safe
  to proceed to `terraform apply`.
- `1`: `TP001` -- stale. The `.tf` source has changed since the plan was
  recorded. Do not apply the saved plan; regenerate it (re-run your plan
  stage, then `record` again).
- `2`: usage error -- manifest file not found or not a valid tfplanstale
  manifest, `.tf` directory not found, or directory contains no `.tf`
  files.

Example (fresh):

```bash
$ tfplanstale check tfplanstale-manifest.json ./infra
OK: current .tf source matches the source recorded at plan-generation time.
  hash: sha256:5a836a8a...
$ echo $?
0
```

Example (stale):

```bash
$ tfplanstale check tfplanstale-manifest.json ./infra
[BLOCKER] TP001: current .tf source does not match the source recorded at plan-generation time -- the saved plan is stale, do not apply it, regenerate the plan
  recorded hash: sha256:5a836a8a...
  current hash:  sha256:f368bc8f...
$ echo $?
1
```

Example (`--json`, stale):

```bash
$ tfplanstale check tfplanstale-manifest.json ./infra --json
{
  "stale": true,
  "findings": [
    {
      "rule": "TP001",
      "severity": "blocker",
      "message": "current .tf source does not match the source recorded at plan-generation time -- the saved plan is stale, do not apply it, regenerate the plan"
    }
  ],
  "recorded_tf_source_hash": "sha256:5a836a8a...",
  "current_tf_source_hash": "sha256:f368bc8f...",
  "plan_config_hash": "sha256:1ad70ab3..."
}
$ echo $?
1
```

## CI wiring

See [examples/github-actions.yml](../examples/github-actions.yml) for a
full plain-GitHub-Actions example: a `plan` job runs `terraform plan`,
`terraform show -json`, and `tfplanstale record`, uploading both the plan
and the manifest as artifacts; a separate, manually-triggered `apply` job
downloads those artifacts, runs `tfplanstale check` before
`terraform apply`, and fails the job (exit 1) if the source has drifted.

The same pattern applies to GitLab CI, CircleCI, Jenkins, or any other
plain CI system that doesn't already gate plan/apply through Atlantis,
Spacelift, or env0 -- see [DETAILS.md](../DETAILS.md) for why those
platforms' users likely don't need this tool.

## What tfplanstale does NOT do

- It does not invoke `terraform` and does not require Terraform to be
  installed on the machine running tfplanstale.
- It does not parse HCL or re-implement Terraform's configuration-merging
  logic (variable defaults, `for_each`/`count` expansion, remote state
  data merging). See DETAILS.md for the reasoning.
- It does not detect staleness from a plan file alone, without a prior
  `record` call -- see DETAILS.md's "honest bottom line" section.
- It is not a substitute for Atlantis/Spacelift/env0 if you already run
  one of those; it targets teams that don't.
