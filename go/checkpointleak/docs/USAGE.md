# Usage

```
checkpointleak scan <repo-dir> [--json] [--strict] [--exclude-dir=name]
```

`<repo-dir>` must be a directory inside (or the root of) a git working
tree. `checkpointleak` resolves it to the repository's top-level directory
via `git rev-parse --show-toplevel` before scanning, so you can point it
at any subdirectory of a repo.

## Flags

- `--json` — emit findings as a JSON array instead of human-readable text.
  Empty result is `[]`.
- `--strict` — also treat `CL002` (warning: an untracked, ungitignored,
  non-LFS-covered checkpoint file — a near-miss) as a failing condition
  (exit 1). Off by default, since CL002 files are not yet actually
  committed.
- `--exclude-dir=name` — add a directory name to skip while walking the
  repo tree. Repeatable; the first occurrence replaces the built-in
  default list (`node_modules`, `vendor`, `.git`).

## Exit codes

| Code | Meaning |
|---|---|
| `0` | No `CL001` findings (and no `CL002` findings if `--strict` was passed) |
| `1` | At least one `CL001` finding, or a `CL002` finding under `--strict` |
| `2` | Usage error: not a git repository, directory not found, or an unrecognized flag |

## Findings

| Rule | Severity | Meaning |
|---|---|---|
| `CL001` | blocker | A model checkpoint/weight file is currently tracked by git and NOT covered by any applicable Git LFS filter — already bloating the repo's permanent history. |
| `CL002` | warning (also fails under `--strict`) | A model checkpoint/weight file is untracked, not gitignored, and not LFS-covered — one `git add .` away from `CL001`. |

Full rationale for the extension list, the context heuristics for
`.pkl`/`.pickle`/`.bin`, and the `.gitattributes`/`.gitignore` matcher's
exact scope is in [../DETAILS.md](../DETAILS.md).

## Example output

Text (default):

```
$ checkpointleak scan .
[CL001] BLOCKER: checkpoints/model.pt (247.3MB) is a git-tracked model checkpoint/weight file with no applicable Git LFS filter — it is already permanently bloating this repo's history. Remediate with `git lfs track "*.pt"` followed by `git lfs migrate import --include="checkpoints/model.pt"` (rewrites history), or move the artifact to a model registry / Hugging Face Hub / DVC remote and reference it there instead

1 finding(s)
```

JSON:

```
$ checkpointleak scan . --json
[
  {
    "rule": "CL001",
    "severity": "blocker",
    "path": "checkpoints/model.pt",
    "sizeHuman": "247.3MB",
    "message": "checkpoints/model.pt (247.3MB) is a git-tracked model checkpoint/weight file with no applicable Git LFS filter — it is already permanently bloating this repo's history. Remediate with `git lfs track \"*.pt\"` followed by `git lfs migrate import --include=\"checkpoints/model.pt\"` (rewrites history), or move the artifact to a model registry / Hugging Face Hub / DVC remote and reference it there instead"
  }
]
```

## Pre-commit hook

Add to `.git/hooks/pre-commit` (or wire into a framework like
[pre-commit](https://pre-commit.com/)):

```sh
#!/bin/sh
checkpointleak scan . || {
  echo "checkpointleak found a blocking issue — see above." >&2
  exit 1
}
```

## CI example (GitHub Actions)

```yaml
- name: Check for un-LFS'd model checkpoints
  run: |
    go install github.com/jay-tank/checkpointleak@latest
    checkpointleak scan .
```

## Remediating a CL001 finding

Two supported paths, both mentioned in the finding message itself:

1. **Migrate the existing file(s) to Git LFS:**
   ```sh
   git lfs install
   git lfs track "*.pt"
   git lfs migrate import --include="checkpoints/model.pt"
   git add .gitattributes
   git commit -m "migrate checkpoints to Git LFS"
   ```
   `git lfs migrate import` rewrites history for the migrated paths, so
   coordinate with your team before running it on a shared branch.
2. **Stop versioning the weight file in git entirely** — push it to a
   model registry, Hugging Face Hub, or a DVC remote, and commit only a
   small reference (a URL, a hash, a `.dvc` pointer file) in its place.

## What this does NOT do

- It does not run `git lfs install`, `git lfs track`, or
  `git lfs migrate` for you — it only tells you the commands to run.
- It does not rewrite git history.
- It does not scan git **history** for checkpoints already committed and
  later deleted — only the current working tree / index state. A file
  removed from HEAD but still present in an earlier commit will not be
  flagged (its blob is still bloating the repo, but that requires a
  history scan, a different and heavier operation than this tool
  performs).
- It does not parse checkpoint file contents (no pickle deserialization,
  no HDF5/ONNX parsing) — see [../DETAILS.md](../DETAILS.md).
