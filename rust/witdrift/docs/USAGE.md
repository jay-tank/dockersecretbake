# Usage

## Command

```
witdrift diff <old.wit> <new.wit> [--json]
```

- `<old.wit>` / `<new.wit>` — paths to two versions of a single
  self-contained WIT interface file.
- `--json` — emit findings as a JSON array instead of the default
  human-readable text report.

## Exit codes

| Code | Meaning |
|------|---------|
| `0`  | No breaking changes found. |
| `1`  | One or more breaking changes found. |
| `2`  | Usage error, or the files could not be read/parsed. |

## Rules (v0.1)

All rules are blockers — any finding causes exit code `1`.

| Code    | Trigger |
|---------|---------|
| `WD001` | A function present in the old interface is absent in the new one. |
| `WD002` | A function present in both interfaces has a changed parameter list (count, order, or type) or a changed return type. |
| `WD003` | A record type present in both interfaces has a field removed. |

Additions (new functions, new record fields, new interfaces) are never
flagged — v0.1 only reports removals and signature changes to existing
items.

## Output format

Text (default):

```
Found <N> breaking change(s):

  [<CODE>] (<interface>) <message>
```

or, when there are none:

```
No breaking changes found.
```

JSON (`--json`):

```json
[
  {
    "code": "WD001",
    "interface": "stock",
    "message": "function 'remove' in interface 'stock' was removed — importers calling it will fail to link against the new interface"
  }
]
```

An empty array `[]` means no breaking changes were found.

## Scope note

`witdrift` v0.1 parses single self-contained `.wit` files (one `package`
declaration, one or more `interface` blocks in that same file). It does not
resolve multi-file WIT packages with cross-file `use` dependencies — see
DETAILS.md for the full list of what's deferred to v0.2.
