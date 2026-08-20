# rotorunbook

Lints an operational runbook (Markdown) for drift against what your
infrastructure/tooling actually looks like today.

Ops/SRE runbooks — credential rotation, incident response, disaster
recovery — are free-text docs that quietly drift out of sync: an env var
gets renamed, a config file moves, a CLI migrates from v1 to v2 syntax, and
the runbook still confidently tells the on-call engineer to run the old
command. rotorunbook gives you a deterministic, CI-friendly check against
a small manifest of ground truth instead of relying on someone noticing
during an actual incident.

## What it checks (v0.1)

- **RR001 — unknown env var**: an env var referenced in the runbook
  (`$FOO` / `${FOO}`) that isn't in your `env_vars` manifest.
- **RR002 — missing file path**: a backtick-quoted file path the runbook
  points at that doesn't exist under your `repo_root`.
- **RR003 — stale CLI flag**: a flag used in a fenced shell code block
  that your `tools` manifest marks as stale/removed for that command
  (e.g. an AWS CLI v1 flag after your team's v2 migration).

Each check is opt-in — omit the corresponding manifest key to skip it.

## Install

```bash
gem install rotorunbook
```

## Usage

```bash
rotorunbook check examples/runbook.md --manifest examples/manifest.yml
```

See [docs/USAGE.md](docs/USAGE.md) for the manifest format and library API.

## License

MIT
