# DETAILS

## What helpdrift actually does

1. Determines a command to run (explicit `--cmd`, or auto-detected from a
   project directory) and a README.md to check against.
2. Extracts a "documented usage" fenced code block from the README using a
   heading + proximity heuristic (below), or an explicit override.
3. Actually executes the target command as a real subprocess (this is not a
   simulation -- it inherits the target's runtime dependencies and must be
   runnable in `PATH`).
4. Normalizes both texts (whitespace rule below) and compares them.
5. Reports `HD001` with a real unified diff if they differ; otherwise
   reports a match. If no usage block could be found, this is a skip/no-op,
   never a failure, exit code `0`.

## A different category of tool: live doc-verification, not static analysis

Every other package in this workspace is pure static analysis: it parses
source text and never executes anything the target project wrote. helpdrift
is deliberately different -- it is a **live doc-verification** tool. To
compare against the truth (the actual `--help` output), it must run the
target tool's `--help` invocation in a real subprocess. That means:

- The target tool must already be installed and executable in `PATH` (or
  addressable by a relative/absolute path) in the environment helpdrift runs
  in. helpdrift does not vendor, build, or discover binaries across
  languages -- it just calls `subprocess.run()` on the command string you
  give it (or that auto-detection derived).
- This is still zero-config and CI-friendly in the normal case: by the time
  you're testing your own package in CI, you've already run `pip install -e .`
  or `npm run build` (or equivalent) as an earlier CI step, so the tool is
  already on `PATH`. helpdrift is meant to run as one more step right after
  that, in the same job -- not as a cross-environment or cross-language
  binary locator.
- If the command can't be run at all (binary missing, non-zero exec
  failure, timeout), helpdrift reports a usage error (exit code `2`),
  distinct from a documentation mismatch (exit code `1`).

## Usage-block extraction heuristic

helpdrift looks for the **first** fenced code block (` ``` ` or `~~~`,
optionally tagged, e.g. ` ```text `, ` ```console `, ` ```bash `, ` ```sh `)
that appears "close enough" after a heading whose text matches (case
insensitive, punctuation stripped) one of: `usage`, `cli`, `commands`,
`getting started`.

"Close enough" means the fenced block must start either:

- within the next **3 headings** after the matching heading (of any level),
  **or**
- within the next **500 characters** of raw README source after the end of
  the matching heading's line,

whichever bound is reached first is treated as satisfied (either condition
being true is enough -- this is deliberately permissive so that a short
paragraph of prose between the heading and the code fence doesn't cause a
miss). The file is scanned top to bottom and the first heading that both
matches AND has a nearby fenced block wins.

This heuristic is intentionally simple and can pick the wrong block on
unusual READMEs (e.g. a "Usage" heading followed immediately by a long
prose section and then an unrelated code sample). When it does, use one of:

- `--block-index N` -- use the Nth fenced code block in the file (0-based),
  ignoring the heading heuristic entirely.
- `--line-range START:END` -- use the literal README source lines
  `START` through `END` (1-based, inclusive) as the usage text, bypassing
  fence detection entirely (useful for READMEs that don't fence their usage
  block at all).

These two override flags are mutually exclusive.

## Whitespace normalization rule

Before comparing the actual `--help` output to the documented usage text,
both are normalized identically:

1. Split into lines (CRLF/CR are normalized to LF first).
2. Per line: collapse any run of spaces/tabs into a single space, then strip
   leading and trailing whitespace from the line.
3. Leading and trailing **fully blank** lines (after step 2) are dropped
   from the ends of the whole text. Blank lines in the middle of the text
   are preserved as empty strings, so paragraph breaks inside multi-section
   `--help` output are not silently collapsed together.

The two normalized line lists are compared for exact equality. Any
difference is reported as `HD001` with a real `difflib.unified_diff` between
the two normalized texts (documented text as "from", actual output as "to").

## Auto-detection (v0.1 scope)

Given just a directory, helpdrift looks for `README.md` (or `readme.md` /
`Readme.md`) and then tries, in order:

- **Python**: `pyproject.toml`'s `[project.scripts]` table -- the first
  entry's key is used as `<command>`, invoked as `<command> --help`.
- **Node.js**: `package.json`'s `bin` field -- a string value uses the
  package's `name`; an object value uses its first key.

**Documented future-work gap**: Cargo (`Cargo.toml`'s `[[bin]]` entries) and
Go (module/binary names from `go.mod` + build targets) are **not**
auto-detected in v0.1. For Rust and Go projects, pass `--cmd` explicitly,
e.g. `helpdrift check --cmd "./target/release/mytool --help" --readme README.md`.
Both are natural additions for a future version once there's a concrete
convention to standardize on (Cargo's `[[bin]].name` is a reasonable
candidate; Go binary naming is less standardized across `go build -o`
usage).

## Findings

- **HD001** (blocker) -- the actual `--help` output and the README's
  documented usage block differ after normalization. Includes a unified
  diff. This is the only finding code in v0.1.

## Gap analysis and differentiation

Before building helpdrift, I searched for existing tools that do exactly
this (execute a CLI's real `--help` and diff it against a README's
documented usage block, with zero configuration). What exists:

- **`markdown-clitest`**, **`md-cli-test`** (Rust), **`cram`**, **`mdsh`**,
  **`phmdoctest`**, **`pytest-markdown-docs`** / **`pytest-markdoctest`**,
  **`markdown-doctest`** (JS) -- these are all general-purpose "run the code
  blocks in this Markdown file as tests" runners. They are more powerful and
  more general than helpdrift (they can run arbitrary code, assert on
  arbitrary output, chain multiple blocks), but that generality is exactly
  the cost: you must annotate the Markdown yourself (special comments,
  fenced-block tags, a config file mapping blocks to expected behavior) and
  write a test harness around them. None of them is purpose-built for the
  single, extremely common "does my README's copy-pasted `--help` block
  still match reality" check.
- The `comm -23` / manual-script style approaches described in blog posts
  about doc-drift detection are project-specific hand-rolled scripts, not a
  reusable, installable tool.
- No tool found does, out of the box with zero markdown annotation: detect a
  usage section by heading heuristic, run the project's own `--help`, and
  diff the two, exiting non-zero in CI.

**helpdrift's differentiation**: it needs zero markdown annotation and zero
test-harness configuration for the single most common case (README usage
block vs. `--help` output). Point it at a directory or a `--cmd`/`--readme`
pair and it works. It intentionally does one thing (this one comparison)
rather than being a general Markdown-as-shell-script runner -- that's a
narrower, more opinionated tool, which is the whole point: `pip install
helpdrift && helpdrift check .` vs. writing a `cram` test file or a
`pytest-markdown-docs` config.
