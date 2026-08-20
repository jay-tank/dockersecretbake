# i18ndrift — Usage

## Library API

```ruby
require "i18ndrift"

flat_locales = I18nDrift::Loader.load_files(Dir["config/locales/*.yml"])
# => { "en" => { "greeting" => "Hello", "users.show.title" => "Profile", ... },
#      "fr" => { "greeting" => "Bonjour", ... } }

findings = I18nDrift.check(flat_locales: flat_locales, base_locale: "en")
```

You can also build `flat_locales` yourself (e.g. from a hash you already
have in memory) via `I18nDrift::Flattener.flatten(nested_hash)` for each
locale, without going through `Loader` at all.

### Return value

An `Array<I18nDrift::Finding>`. Each `Finding` has:

- `code` — `"ID001"` (missing key) or `"ID002"` (blank value)
- `locale` — the locale where the problem was found
- `key` — the dotted translation key
- `message` — human-readable description
- `#to_h` — plain hash of the above four keys

## CLI

```bash
i18ndrift check --base LOCALE FILE [FILE...] [--json]
```

Options:

- `--base LOCALE` (default `en`) — the locale all others are compared
  against. Must be present as a top-level key in at least one given file.
- `--json` — emit `{"findings": [...]}` instead of plain text.

Positional arguments are one or more YAML file paths (shell-glob them,
e.g. `config/locales/*.yml`) — each following the standard Rails
convention of a single top-level locale key.

### Exit codes

- `0` — no findings.
- `1` — one or more findings.
- `2` — usage error (missing files, unknown subcommand, base locale not
  found in the given files).

### Example

`config/locales/en.yml`:

```yaml
en:
  greeting: "Hello"
  users:
    show:
      title: "Profile"
      edit_link: "Edit profile"
```

`config/locales/fr.yml`:

```yaml
fr:
  greeting: ""
  users:
    show:
      title: "Profil"
```

```bash
$ i18ndrift check --base en config/locales/en.yml config/locales/fr.yml
i18ndrift: 2 finding(s)
[ID001] key "users.show.edit_link" exists in "en" but is missing from "fr"
[ID002] key "greeting" has a blank value in "fr"

$ echo $?
1
```

With `--json`:

```bash
$ i18ndrift check --base en config/locales/en.yml config/locales/fr.yml --json
{"findings":[{"code":"ID001","locale":"fr","key":"users.show.edit_link","message":"key \"users.show.edit_link\" exists in \"en\" but is missing from \"fr\""},{"code":"ID002","locale":"fr","key":"greeting","message":"key \"greeting\" has a blank value in \"fr\""}]}
```

## CI integration

```yaml
- name: Check translation completeness
  run: |
    gem install i18ndrift
    i18ndrift check --base en config/locales/*.yml
```

A non-zero exit fails the build, catching drift at PR time instead of in
production.
