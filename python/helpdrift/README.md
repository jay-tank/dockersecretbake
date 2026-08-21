# helpdrift

Runs a CLI tool's real `--help` output and diffs it against the usage block
documented in that project's own `README.md`. Catches the common case where
a flag is added, removed, or renamed in code but the README's copy-pasted
usage block never gets updated.

## Why

READMEs almost always have a fenced code block showing `mytool --help`
output, pasted in once and then forgotten. helpdrift actually runs your
tool's `--help` flag and compares the real text against that block, so drift
gets caught in CI instead of by a confused user.

## Install

```bash
pip install helpdrift
```

## Usage

```
usage: helpdrift check [-h] [--cmd CMD] [--readme README]
                        [--block-index BLOCK_INDEX]
                        [--line-range START:END] [--timeout TIMEOUT] [--json]
                        [target]

positional arguments:
  target                A project directory to auto-detect (looks for
                        README.md and a CLI entry point in
                        pyproject.toml/package.json), used when
                        --cmd/--readme are not both given. Defaults to the
                        current directory.

options:
  -h, --help            show this help message and exit
  --cmd CMD             The full command to run, e.g. "mytool --help".
                        Overrides auto-detection.
  --readme README       Path to the README.md to check against. Overrides
                        auto-detection.
  --block-index BLOCK_INDEX
                        Use the Nth fenced code block in the README (0-
                        based), skipping the heading heuristic.
  --line-range START:END
                        Use this literal 1-based inclusive README line range
                        as the usage text.
  --timeout TIMEOUT     Seconds to wait for the target command to exit
                        (default: 15).
  --json                Emit machine-readable JSON instead of human-readable
                        text.
```

### Explicit command + README

```bash
helpdrift check --cmd "mytool --help" --readme README.md
```

### Auto-detect from a project directory

```bash
helpdrift check .
```

This looks for `README.md` in the given directory and tries to find the
project's own installed CLI name from `pyproject.toml`'s `[project.scripts]`
table or `package.json`'s `bin` field (Python and Node.js only in v0.1 --
see [DETAILS.md](DETAILS.md) for the Cargo/Go gap). The detected tool must
already be installed and runnable in `PATH`.

### Exit codes

- `0` -- the `--help` output matches the documented usage block, or no usage
  block was found (a no-op skip, not a failure).
- `1` -- `HD001`: the `--help` output and the documented usage block differ
  after normalization.
- `2` -- usage error: the given command could not be run at all (e.g. the
  binary isn't installed), or the arguments were invalid.

See [docs/USAGE.md](docs/USAGE.md) for a walkthrough with a real example, and
[DETAILS.md](DETAILS.md) for the exact extraction heuristic, normalization
rule, and how helpdrift compares to related tools.

## License

MIT
