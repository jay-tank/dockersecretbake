# i18ndrift

[![Gem Version](https://img.shields.io/gem/v/i18ndrift.svg)](https://rubygems.org/gems/i18ndrift)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Finds translation keys that are missing or blank across Rails I18n locale
files — before they silently fall back to the base locale or render
`translation missing: ...` in production.

Add a key to `config/locales/en.yml` while shipping a feature, forget
`fr.yml`/`de.yml`, and Rails won't tell you — it just falls back (or shows
the raw key). Today that gap is caught only by manual review or an
ad-hoc rake task per project. i18ndrift is a small, deterministic,
zero-dependency check purpose-built for exactly this.

## Quick start

```bash
gem install i18ndrift
i18ndrift check --base en config/locales/*.yml
```

```
i18ndrift: 2 finding(s)
[ID001] key "users.show.edit_link" exists in "en" but is missing from "fr"
[ID002] key "greeting" has a blank value in "de"
```

Exits `1` if any finding, `0` otherwise — wire it into CI or a pre-commit
hook.

## As a library

```ruby
require "i18ndrift"

flat_locales = I18nDrift::Loader.load_files(Dir["config/locales/*.yml"])

findings = I18nDrift.check(flat_locales: flat_locales, base_locale: "en")

findings.each { |f| puts "[#{f.code}] #{f.message}" }
```

## v0.1 scope

- Two checks: **ID001** (a key exists in the base locale but is entirely
  missing from another locale) and **ID002** (a key exists but its value
  is blank — `nil` or an empty/whitespace-only string).
- Reads plain YAML files in the standard Rails convention (a single
  top-level locale key, e.g. `en:`) — no live Rails app, database, or
  I18n gem dependency required.
- Not in scope yet: pluralization-key completeness (`one`/`other`/`few`
  sub-key coverage), interpolation-placeholder consistency (`%{name}`
  present in one locale's string but not another's), and flagging
  extra/orphaned keys that exist in a non-base locale but not the base.

See [DETAILS.md](DETAILS.md) for the full design and
[docs/USAGE.md](docs/USAGE.md) for the complete API/CLI reference.

## Requirements

Developed and tested against Ruby 3.0.2. No known incompatibility with
newer 3.x versions, but not yet verified against them.

## License

MIT
