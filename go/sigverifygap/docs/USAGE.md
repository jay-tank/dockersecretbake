# Usage

```
sigverifygap check <dir> [--json] [--strict]
```

## Arguments

- `<dir>` — a directory to scan recursively. `sigverifygap` walks the whole
  tree (skipping `.git`) and classifies every file it finds:
  - `.github/workflows/*.yml` / `*.yaml` — parsed as GitHub Actions workflows
  - a file literally named `.gitlab-ci.yml` — parsed as GitLab CI
  - every other `*.yaml`/`*.yml` file — attempted as a Kubernetes manifest

## Flags

- `--json` — emit findings as an indented JSON array instead of human-readable text.
- `--strict` — also exit non-zero (`1`) when only SV002 (warning) findings exist. Without `--strict`, SV002 findings are printed but exit `0`.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Clean, or only SV002 findings without `--strict` |
| `1` | At least one SV001 (blocker) finding, or an SV002 finding with `--strict` |
| `2` | Usage error: the directory doesn't exist or isn't a directory |

## Ignoring intentional cases

Two mechanisms exist for images/steps that are legitimately unverified
(e.g. a local dev-only base image, a smoke-test step that never touches
a real registry):

### 1. `.sigverifygapignore` (path/substring based)

Place a `.sigverifygapignore` file at the root of the directory you scan.
Each non-empty, non-`#`-prefixed line is a plain substring pattern matched
against either the relative file path or the matched line's text (the
shell command, or the image reference):

```
# ignore this dev-only manifest entirely
dev-tools/local.yaml

# ignore any image reference containing this substring
registry.example.com/scratch-tools/
```

### 2. Inline marker (line based)

Add `sigverifygap:ignore` anywhere as a trailing comment on the specific
line to suppress just that one match:

```yaml
- name: Local smoke test only (not a real deploy)
  run: |
    docker run --rm registry.example.com/app:latest echo hi # sigverifygap:ignore
```

Note: this only works inside YAML **block scalars** (`run: |` / `run: >`)
or list-item strings that don't get comment-stripped by a YAML parser —
which is how this tool reads pipeline files (see [../DETAILS.md](../DETAILS.md)).
A single-line `run: docker push foo # sigverifygap:ignore` written as a
plain YAML scalar has its trailing `#comment` stripped by the YAML grammar
itself before this tool ever sees it, so prefer the `.sigverifygapignore`
file for single-line steps, or switch the step to a `run: |` block.

## Examples

Check a repository checkout:

```bash
sigverifygap check .
```

JSON output for tooling:

```bash
sigverifygap check . --json
```

Fail CI on any finding, including lower-confidence SV002 warnings:

```bash
sigverifygap check . --strict
```

## CI integration (GitHub Actions example)

```yaml
- name: Check for unverified image signatures
  run: |
    go install github.com/jay-tank/sigverifygap@latest
    sigverifygap check .
```

The job fails only when an image is pushed/run/deployed with no
`cosign verify` step anywhere in the same pipeline file (SV001). Add
`--strict` to also fail on SV002 warnings once your manifests are covered
by an admission policy resource you keep in the same tree.

## What is (and isn't) checked

- GitHub Actions: any step's `run:` text containing `docker push`,
  `docker run`, `kubectl apply`, `helm install`, or `helm upgrade`, gated on
  whether `cosign verify` appears anywhere in the same workflow file.
- GitLab CI: the same keyword/gate check applied to `.gitlab-ci.yml`.
- Kubernetes manifests: `Deployment`/`Pod`/`DaemonSet`/`StatefulSet`
  `spec...containers[].image` and `initContainers[].image` values, gated on
  whether a Kyverno `ClusterImagePolicy`/`ImageVerificationPolicy`,
  Connaisseur `ImagePolicy`, or a Kyverno `ClusterPolicy` containing a
  `verifyImages` rule is found anywhere in the scanned tree.
- Helm-templated manifests (containing unresolved `{{ }}` directives) are
  skipped entirely — there is no template engine here. Run `helm template`
  first and point `sigverifygap` at the rendered output for coverage.
- This tool never contacts a registry, a cluster, or Sigstore's transparency
  log — it is a pure, offline, text/YAML-based static analysis.
