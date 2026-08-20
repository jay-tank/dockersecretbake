# Usage

## Command

```
serdedrift diff <old.rs> <new.rs>
```

- `<old.rs>` / `<new.rs>` — paths to two versions of a single Rust source
  file containing `#[derive(Serialize, Deserialize)]` (or either one)
  structs/enums.

## Exit codes

| Code | Meaning |
|------|---------|
| `0`  | No breaking changes found. |
| `1`  | One or more breaking changes found. |
| `2`  | Usage error, or a file could not be read/parsed. |

## Rules (v0.1)

All rules are blockers — any finding causes exit code `1`. Only
containers deriving `Deserialize` are checked, since the risk is reading
old data with a new type.

| Code    | Trigger |
|---------|---------|
| `SD001` | A field/variant present in the old shape has no counterpart in the new shape (by Rust identifier or by any of its old wire names), and it has no default (`#[serde(default)]` or `Option<_>`). |
| `SD002` | A field's primary wire name changed (implicit via `rename_all`, or explicit `#[serde(rename)]`) and the new field does not carry `#[serde(alias = "<old wire name>")]`. |
| `SD003` | A wire name previously accepted via `#[serde(alias = "...")]` is no longer accepted by anything on the same field in the new shape. |

Additions (new fields, new containers) and defaultable removals
(`Option<_>` or `#[serde(default)]` fields being dropped) are never
flagged — v0.1 only reports changes that can cause a hard deserialization
failure or a silent, unrecoverable field loss for non-defaultable data.

## Output format

```
Found <N> breaking change(s):

  [<CODE>] (<container>) <message>
```

or, when there are none:

```
No breaking changes found.
```

## Scope note

`serdedrift` v0.1 diffs two single Rust source files passed directly on
the command line, matching structs/enums by name within each file. It
does not resolve types across files/crates, does not model
`#[serde(flatten)]`, and does not analyze enum tagging-representation
changes beyond field/variant tracking — see DETAILS.md for the full list
of what's deferred to v0.2.
