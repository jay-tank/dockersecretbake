# Examples

These directories are illustrative file layouts, not real git repositories
(checkpointleak needs an actual `.git` to check tracked/untracked state and
`.gitattributes`/`.gitignore` chains, so a static example directory can't
fully reproduce it — see the integration tests in the package root, which
build real throwaway git repos, for that).

- `leaky-repo/` — shows both finding shapes: `checkpoints/model.pt` would
  be tracked with no LFS coverage (`CL001`), and
  `services/worker/pytorch_model.bin` (sitting next to a `config.json`,
  the classic Hugging Face save-directory layout) is untracked, not
  gitignored, and not LFS-covered (`CL002`). `services/worker/model.ckpt`
  is deliberately covered by the repo's root `.gitignore` (`*.ckpt`), so
  it produces no finding at all — a demonstration of the "gitignored, so
  safe" exemption.
- `clean-repo/` — shows the safe shape: a `.gitattributes` with a real
  `filter=lfs` rule for `*.pt`/`*.ckpt`, plus a checkpoint file that
  matches it.

To turn `leaky-repo/` into something you can actually scan:

```sh
cp -r examples/leaky-repo /tmp/leaky-demo
cd /tmp/leaky-demo
git init -q
git add checkpoints/model.pt
git commit -q -m "oops"
checkpointleak scan .
```

Expected output:

```
[CL001] BLOCKER: checkpoints/model.pt (45B) is a git-tracked model checkpoint/weight file with no applicable Git LFS filter — it is already permanently bloating this repo's history. Remediate with `git lfs track "*.pt"` followed by `git lfs migrate import --include="checkpoints/model.pt"` (rewrites history), or move the artifact to a model registry / Hugging Face Hub / DVC remote and reference it there instead
[CL002] WARNING: services/worker/pytorch_model.bin (21B) is an untracked model checkpoint/weight file, not excluded by any applicable .gitignore, and not covered by Git LFS — one `git add .` away from permanently bloating this repo's history. Add a Git LFS rule first (`git lfs track "*.bin"`) or gitignore it before committing

2 finding(s)
```

(exact byte counts depend on the fixture file contents shipped in this repo)

And for the clean example:

```sh
cp -r examples/clean-repo /tmp/clean-demo
cd /tmp/clean-demo
git init -q
git add .
git commit -q -m "init"
checkpointleak scan .
```

Expected output:

```
checkpointleak: no issues found
```
