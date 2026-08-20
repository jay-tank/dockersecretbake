# Usage

## CLI

```bash
rotorunbook check RUNBOOK.md --manifest MANIFEST.yml [--json]
```

Exit codes:

- `0` — no drift found
- `1` — findings reported
- `2` — usage error (missing args, bad files)

## Manifest format

```yaml
env_vars:
  - DB_HOST
  - DB_PASSWORD

repo_root: .

tools:
  aws:
    stale_flags:
      - "--endpoint-url"
```

All three keys are optional; each is independently opt-in:

- Omit `env_vars` to skip the RR001 env-var check entirely.
- Omit `repo_root` to skip the RR002 file-path check entirely.
- Omit `tools` to skip the RR003 stale-flag check entirely.

## Library

```ruby
require "rotorunbook"

runbook_text = File.read("runbook.md")
manifest = {
  "env_vars" => ["DB_HOST", "DB_PASSWORD"],
  "repo_root" => ".",
  "tools" => { "aws" => { "stale_flags" => ["--endpoint-url"] } }
}

findings = Rotorunbook.check(runbook_text, manifest: manifest)
findings.each { |f| puts "#{f.code} line #{f.line}: #{f.message}" }
```

Each finding is a `Rotorunbook::Finding` with `code`, `line`, `subject`,
`message`, and `#to_h`.

## Findings reference

| Code  | Meaning                                                          |
|-------|-------------------------------------------------------------------|
| RR001 | Env var referenced in the runbook is not in the `env_vars` list  |
| RR002 | Backtick-quoted file path is missing under `repo_root`            |
| RR003 | Shell command flag is listed as `stale_flags` for that tool       |
