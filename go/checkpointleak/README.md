# checkpointleak

A static CLI scanner that flags ML model checkpoint/weight files that are
**currently tracked by git** in a repository's working tree **without being
covered by Git LFS** — a common, expensive MLOps repo-hygiene mistake.

Committing a 300MB `.safetensors` or `.ckpt` file straight into git history
permanently bloats that repo: the blob stays in every future clone forever,
even after the file is later deleted, unless someone does a full history
rewrite. It also risks hitting GitHub's hard 100MB per-file push limit
outright.

```sh
$ checkpointleak scan .
[CL001] BLOCKER: checkpoints/model.pt (247.3MB) is a git-tracked model checkpoint/weight file with no applicable Git LFS filter — it is already permanently bloating this repo's history. Remediate with `git lfs track "*.pt"` followed by `git lfs migrate import --include="checkpoints/model.pt"` (rewrites history), or move the artifact to a model registry / Hugging Face Hub / DVC remote and reference it there instead

1 finding(s)
```

## Install

```sh
go install github.com/jay-tank/checkpointleak@latest
```

Or build from source:

```sh
git clone https://github.com/jay-tank/checkpointleak
cd checkpointleak
CGO_ENABLED=0 go build -o checkpointleak .
```

## Usage

```sh
checkpointleak scan <repo-dir> [--json] [--strict] [--exclude-dir=name]
```

- `--json` — emit machine-readable JSON instead of text.
- `--strict` — also fail (exit 1) on CL002 (warning) findings.
- `--exclude-dir=name` — add a directory name to skip while walking the
  repo (repeatable; replaces the built-in exclude list on first use).

Exit codes:

| Code | Meaning |
|------|---------|
| `0`  | No CL001 findings (and no CL002 findings if `--strict`) |
| `1`  | At least one CL001 finding, or a CL002 finding under `--strict` |
| `2`  | Usage error — not a git repository, directory not found, bad flags |

See [docs/USAGE.md](docs/USAGE.md) for CI integration examples.

## What it checks

`checkpointleak` walks a git repository looking for files that look like ML
model checkpoints/weights (see [DETAILS.md](DETAILS.md) for the exact
extension list and context heuristics), then for each one asks:

1. Is it **currently tracked** by git (`git ls-files`)?
2. Is it **covered by a Git LFS filter** (a matching `.gitattributes` rule
   with `filter=lfs`, walked from the file's directory up to the repo
   root)?
3. What's its **actual size on disk**, so the finding is concrete and
   actionable ("247MB checkpoint file", not just a filename)?

### Findings

- **CL001 (blocker)** — the file is git-tracked and NOT LFS-covered. This
  weight is already bloating the repo's permanent history.
- **CL002 (warning)** — the file is untracked, not gitignored, and not
  LFS-covered: a `git add .` away from becoming a CL001.

`checkpointleak` does **not** set up Git LFS or migrate anything itself —
it is a detection/CI-gate tool. It tells you the exact `git lfs track` /
`git lfs migrate` commands to run, or points you at a model registry / DVC
/ Hugging Face Hub instead.

## Why not just use git-sizer or GitHub's own size warnings?

They exist, and they're good at what they do — but neither is
**ML-checkpoint-aware**. See [DETAILS.md](DETAILS.md) for the full,
honest comparison.

## License

MIT — see [LICENSE](LICENSE).
