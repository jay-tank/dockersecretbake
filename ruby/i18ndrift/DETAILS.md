# i18ndrift — Design Details

## Why this exists

Rails I18n has no built-in way to catch a translation key that was added
to one locale file and forgotten in another. A key present in
`config/locales/en.yml` but missing from `fr.yml` doesn't raise or warn at
boot or in development by default — it silently falls back to the base
locale (if `config.i18n.fallbacks` is enabled) or renders a raw
`translation missing: fr.users.show.edit_link` string straight into the
UI, usually first noticed by an end user rather than a developer. Existing
tools (`i18n-tasks`, `rails-i18n`) are large, opinionated, whole-workflow
gems requiring configuration and Rails integration; there is no small,
zero-dependency, CI-friendly checker that does just this one comparison.

## Architecture

- `lib/i18ndrift/flattener.rb` — `Flattener.flatten`, recursively turns a
  nested Rails locale hash into dotted-key => value pairs
  (`{"users"=>{"show"=>{"title"=>"Profile"}}}` →
  `{"users.show.title"=>"Profile"}`). Any non-Hash value (String, Array,
  Numeric, `true`/`false`, `nil`) is treated as a leaf.
- `lib/i18ndrift/loader.rb` — `Loader.load_files`, reads each YAML file
  with `YAML.safe_load`, reads its top-level key(s) as locale code(s) per
  Rails convention, flattens the nested value, and merges same-locale
  data across multiple files (locale files are often split across
  several files per app).
- `lib/i18ndrift/checker.rb` — the actual comparison. For every locale
  other than the base: any base-locale key absent from that locale's key
  set emits **ID001**; any key present in both but blank
  (`nil`/empty/whitespace-only string) in the non-base locale emits
  **ID002**. Keys existing only outside the base locale are ignored
  (not a drift signal in v0.1).
- `lib/i18ndrift/finding.rb` — `Finding`, a keyword-init `Struct` with
  `code`, `locale`, `key`, `message`, and a `#to_h` for rendering.
- `lib/i18ndrift/render.rb` — plain-text and JSON rendering of a findings
  array, shared by the CLI's default and `--json` modes.
- `lib/i18ndrift/cli.rb` — the `i18ndrift check` subcommand: takes
  `--base LOCALE` (default `en`) plus a list of YAML file paths, loads and
  flattens them, runs the check, prints, and returns the process exit
  code (0 clean, 1 findings, 2 usage error).
- `exe/i18ndrift` — the thin executable entry point that requires the
  library and calls `I18nDrift::CLI.run(ARGV)`.

## Checks

- **ID001** — a key exists in the base locale's flattened key set but is
  entirely absent from another locale's. Covers the "added to en.yml,
  forgot fr.yml" case exactly.
- **ID002** — a key exists in both the base locale and another locale,
  but the other locale's value is blank (`nil`, `""`, or whitespace-only).
  A blank translation renders as empty copy where real text is expected —
  distinct from, and just as easy to miss as, a fully missing key.

## Determinism

Pure data transformation — no clock, no network, no database. Given the
same YAML input, output is always identical, so it's exact and
reproducible in CI without any injectable state.

## Package layout

Standard Ruby gem layout, `exe/` (not `bin/`) per gem convention, referenced
via `spec.bindir = "exe"` in the gemspec:

```
i18ndrift/
  lib/i18ndrift.rb          # top-level require, I18nDrift.check entry point
  lib/i18ndrift/            # flattener, loader, finding, checker, cli, render, version
  exe/i18ndrift             # CLI executable
  spec/                     # RSpec suite + locale YAML fixtures
  docs/USAGE.md             # full API/CLI reference
  examples/                 # runnable sample locale files
```

## Testing

Fixture-based, zero network/filesystem-outside-fixtures: RSpec covering
the flattener (nested hashes, leaf types, empty hash), the loader
(single file, multiple locales, merging multiple files for one locale),
the checker (clean sync, ID001, ID002, nil-as-blank, keys existing only
outside the base locale ignored, multiple non-base locales checked
independently), `Finding#to_h`, `Render.text`/`Render.json`, and the CLI
end-to-end against fixture YAML files, checking text and `--json` output
and all three exit codes (0, 1, 2).

## Explicitly out of scope for v0.1

- Pluralization-key completeness (e.g. base locale has `other`/`one`
  sub-keys but a target locale is missing `other`, which CLDR requires).
- Interpolation-placeholder consistency (`%{name}` present in the base
  string but absent/renamed in a translated string).
- Flagging extra/orphaned keys present in a non-base locale but not the
  base locale (unused-translation detection).
- Any live Rails/I18n gem integration — v0.1 reads only raw YAML files.
