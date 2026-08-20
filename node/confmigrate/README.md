# confmigrate

Diffs two versions of a flat config schema (JSON Schema-shaped: field names,
types, required-ness, defaults) and generates a plain-English **migration
guide** — not just a raw diff — describing exactly what a user needs to
change in their own config file to go from the old version to the new one.

```
$ confmigrate before.schema.json after.schema.json
## Migration Guide

This migration involves 6 changes: 2 field removeds, 3 field addeds,
1 default changed. 1 of these change is breaking and requires action: `apiKey`.

1. Field `timeout` was removed. Delete it from your config — it is no
   longer read by the new version.
...
```

## Why

Schema diff tools show you *what* changed structurally. They don't tell a
human operator *what to do about it*. confmigrate turns a structural diff
into migration prose, grounded strictly in facts it can verify from the two
schemas — it never guesses at semantic mappings (e.g. it will not claim
`timeout` was "renamed" to `timeoutMs`; it reports a removal and an addition,
and lets the human make that call).

## v0.1 scope

Three deterministic transformations, diffed at the top level of a flat
config shape:

1. **Field removed**
2. **Field added** (flagged as breaking if newly required with no default)
3. **Field type changed**

Two extra structural facts are also surfaced since they fall out of the same
diff for free: **required-ness changed** and **default value changed**.

## Install

```
npm install confmigrate
```

## Usage

```ts
import { generateMigrationGuide } from "confmigrate";

const before = {
  timeout: { type: "number", required: false, default: 30 },
};
const after = {
  timeoutMs: { type: "number", required: false, default: 30000 },
};

const guide = generateMigrationGuide(before, after);
console.log(guide.markdown);
```

CLI:

```
confmigrate before.schema.json after.schema.json
```

Schema files may be JSON or YAML. See `docs/USAGE.md` for the full API and
`examples/` for a complete before/after pair with its generated guide.

## License

MIT
