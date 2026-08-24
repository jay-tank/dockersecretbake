# Details

## The gap this fills, honestly

A large-file-in-git problem is well known, and generic tools already
address the generic version of it:

- **[git-sizer](https://github.com/github/git-sizer)** — the standard tool
  for auditing repository "bigness": largest blobs, deepest history,
  biggest trees, etc. It is excellent at answering "what in this repo's
  *entire history* is large?" but it has **no concept of file type or
  domain**. It will happily tell you your repo's biggest blob is 500MB
  without ever knowing (or caring) whether that blob is a `.safetensors`
  checkpoint, a video file, or a database dump — and it does not look at
  `.gitattributes`/LFS coverage at all (see
  [github/git-sizer#50](https://github.com/github/git-sizer/issues/50):
  git-sizer has no LFS awareness by design, since LFS-tracked blobs are
  replaced by small pointer files in the git object database anyway — so
  it structurally can't tell you "this checkpoint file's blob isn't LFS
  pointer-shaped", it can only ever see the pointer, not the underlying
  large-file risk it represents).
- **GitHub's own push-time size warnings/hard limits** — GitHub warns at
  50MB and hard-blocks at 100MB per file on push. This is a *push-time*
  safety net, not a *pre-commit/CI-gate* tool: it fires late (after the
  developer has already committed, sometimes after significant local
  history has been built on top), it is GitHub-specific (doesn't help on
  GitLab/Bitbucket/self-hosted), and — like git-sizer — it has no concept
  of "this specific file being over budget is an ML checkpoint that should
  go through LFS or a model registry" vs. "this is some other large binary
  that maybe genuinely belongs in git". It also does nothing at all for a
  40MB `.pt` file that's well under the threshold but still shouldn't be
  committed directly.
- **Commercial SCA/AI-security platforms** (e.g. Mend.io's "AI Model
  Artifact Detection") do the ML-artifact-aware version of this, but as
  part of a broader paid platform, not as a small, focused, open-source
  static CLI a team can drop into their own CI for free.

What none of these do, as a standalone free CLI: recognize the **specific
ML checkpoint/weight file extensions** (`.pt`, `.safetensors`, `.ckpt`,
etc.), check whether each one is **both git-tracked and NOT LFS-covered**
right now (the actual "you are about to bloat this repo forever, or
already have" condition), and give **ML-specific remediation advice**
("migrate to Git LFS", "use Hugging Face Hub/DVC/a model registry
instead") in the finding message itself, in a git-tracked/LFS-uncovered
static-CLI-gate shape. That is the gap `checkpointleak` fills.

## Extension list and context heuristics — the exact scope

### Always-flagged extensions (unambiguous)

These formats are, for all practical purposes, exclusively produced by ML
training/serialization frameworks — nothing else plausibly writes a
`.safetensors` file — so they are flagged unconditionally, with no
additional context check:

| Extension | Typical origin |
|---|---|
| `.pt`, `.pth` | PyTorch |
| `.ckpt` | PyTorch Lightning / generic checkpoint |
| `.h5`, `.hdf5` | Keras / TensorFlow HDF5 weights |
| `.safetensors` | Hugging Face safetensors |
| `.onnx` | ONNX |
| `.pb` | TensorFlow frozen graph |
| `.npz` | NumPy compressed array archive (very commonly used for weight
  dumps, though also used for arbitrary numeric data — treated as
  always-flag here as a deliberate high-recall choice; see "known
  trade-offs" below) |

### Context-dependent extensions (ambiguous)

`.pkl` / `.pickle` and `.bin` are used constantly for things that are
**not** model weights (arbitrary Python pickled objects, compiled
binaries, raw data dumps, etc.), so flagging every one of them
unconditionally would be a very high false-positive-rate tool. Instead,
`checkpointleak` only flags them when the containing directory shows
**model-directory-shaped context** — implemented in `isModelDirContext`
(`scan.go`) as: the file's directory (checked as a path relative to the
scanned repo root, evaluated segment-by-segment, never as an absolute
filesystem path — see "known trade-offs/limits" below) is considered a
model directory if **any** of the following hold:

1. Some path segment below the repo root contains one of `model`,
   `checkpoint`, `weights`, or `ckpt` (case-insensitive substring match),
   e.g. `checkpoints/epoch1/`, `model_weights/`, `models/run-42/`.
2. The same directory also directly contains one of the classic
   "model save directory" sibling files: `config.json`,
   `tokenizer.json`, `tokenizer_config.json`, `vocab.txt`,
   `model_index.json`, `saved_model.pb` (the canonical Hugging Face /
   Keras save-directory layout — a `pytorch_model.bin` sitting next to a
   `config.json` is the textbook case this exists for).
3. The same directory also directly contains a file with one of the
   always-flag extensions above (e.g. a `.bin` shard sitting next to a
   `.safetensors` shard).

If none of these hold, a lone `.pkl` or `.bin` file is left alone — this
is a deliberate false-negative in exchange for not flagging every stray
pickle file in a repo.

### Known trade-offs and limits (documented honestly)

- **`.npz` is always-flag, not context-gated.** NumPy's `.npz` format is
  also used for plain scientific-data arrays with no ML weights involved.
  This is a deliberate high-recall choice consistent with the
  always-flag list's rationale (better to occasionally flag a large
  non-model `.npz` than silently miss a real weight dump), but it is
  the one always-flag extension where a false positive is genuinely
  plausible — worth knowing before wiring `--strict` into a hard gate.
- **The model-dir-name-marker check only ever looks at path segments
  *below the scanned repo root***, never the absolute filesystem path
  outside it. This is intentional: if it inspected the absolute path, a
  repo simply checked out under a personal folder like
  `~/my-model-experiments/repo` would cause every `.bin`/`.pkl` file
  anywhere in that repo to be flagged, purely because of the clone
  location's name — an accident of the local filesystem, not a property
  of the repo itself. Restricting the check to repo-relative segments
  avoids that class of false positive entirely.
- **The heuristic is directory-shaped, not content-shaped.** `checkpointleak`
  never opens/parses the checkpoint files themselves (no pickle
  deserialization, no HDF5/ONNX parsing) — deserializing an untrusted
  pickle file is itself a well-known security foot-gun, and parsing every
  binary format above would be a large, fragile undertaking for a
  static/fast CLI. All of `checkpointleak`'s signal comes from filenames,
  directory names, sibling-file presence, `git ls-files`, and
  `.gitattributes`/`.gitignore` pattern text — never from file contents.

## The git-tracked exception, same as dotenvleak

Like the author's `dotenvleak` package, `checkpointleak` shells out to
`git` (`os/exec`) rather than statically re-implementing git's own
tracking model. Whether a file is *currently* tracked is a
git-index-defined concept (sparse-checkout, submodules, etc. all factor
in) that only `git` itself answers authoritatively — reimplementing that
from scratch would be a strictly worse, more bug-prone answer than asking
git directly. This is the one deliberate exception to "purely static
parsing" in this tool, exactly as documented in dotenvleak's `DETAILS.md`.

## The `.gitattributes` / `.gitignore` pattern matcher — exact scope

`checkpointleak` implements its own pragmatic parser/matcher for both
`.gitattributes` (to determine LFS coverage) and `.gitignore` (to
determine whether an untracked file would actually be safe from
`git add .`), in `patterns.go`. Both files share the same underlying
gitignore-style glob syntax, so one engine serves both consumers. This is
an adaptation of the same approach dotenvleak documents for its own
`gitignore.go` — the honesty about scope is deliberately carried over
unchanged:

**Supported:**
- Blank lines and `#`-comments are ignored.
- A leading `!` negates a pattern (mostly relevant for `.gitignore`;
  harmless if present in a `.gitattributes`).
- A leading `/` anchors the pattern to the directory the file lives in,
  rather than matching at any depth below it.
- A trailing `/` is stripped (the file/directory-only distinction is
  irrelevant here since only plain files are ever matched against these
  patterns).
- `*` matches any run of non-`/` characters within one path segment; `?`
  matches a single non-`/` character.
- `**` as a whole path segment matches zero or more path segments
  (leading, trailing, and interior all supported).
- A pattern containing a `/` anywhere except a single trailing slash is
  anchored to the pattern file's own directory; a pattern with no `/` at
  all matches the basename at any depth below that directory.
- "Last matching pattern wins" precedence across the whole chain from
  repo root down to the candidate file's directory, matching real git's
  precedence rules (a more specific/nested file can override a less
  specific/higher one).
- For `.gitattributes` specifically: everything after the pattern column
  is treated as the attributes text, and a file is considered LFS-covered
  if the winning (last-matching) pattern's attributes text contains the
  substring `filter=lfs`.

**NOT supported (deliberate scope limits):**
- Character classes like `[aA]bc` or `[!ab]` are treated as literal
  characters rather than expanded.
- Escaping a leading `!` or `#` with a backslash.
- Any `.gitattributes` semantics beyond the `filter=lfs` substring check —
  e.g. `.gitattributes` macro attributes (`[attr]lfs filter=lfs ...`)
  referenced by name elsewhere in the file are not expanded; only literal
  `filter=lfs` text on the matching line is recognized. A repo using the
  macro-attribute indirection form would need its `.gitattributes`
  rewritten to the direct form for `checkpointleak` to see the coverage
  (this is a fairly rare authoring style in practice).
- Full shell/glob edge cases around escaped whitespace in exotic
  filenames.

These are the same class of pragmatic, high-value/low-complexity choices
dotenvleak makes for its own `.gitignore` parsing, carried over here for
consistency of both engineering approach and portfolio voice.

## What checkpointleak deliberately does NOT do

- It does not run `git lfs install`, `git lfs track`, or
  `git lfs migrate` on your behalf. It only tells you the exact commands
  to run.
- It does not rewrite git history.
- It does not upload anything anywhere, or talk to Hugging Face Hub, DVC,
  or any model registry API. It is a pure local, static detection/CI-gate
  tool.
- It does not parse or execute checkpoint file contents (see above).
