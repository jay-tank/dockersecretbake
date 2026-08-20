# Usage

## Library API

```ts
import {
  generateMigrationGuide,
  diffSchemas,
  parseSchema,
  noteForChange,
  summarize,
  buildMarkdown,
} from "confmigrate";
import type { ConfigSchema, FieldChange, MigrationGuide } from "confmigrate";
```

### `generateMigrationGuide(before, after): MigrationGuide`

The main entry point. Takes two `ConfigSchema` objects and returns:

```ts
interface MigrationGuide {
  changes: FieldChange[];
  notes: string[];      // one prose paragraph per change, same order
  summary: string;      // short overview paragraph
  markdown: string;      // summary + numbered notes as one document
}
```

### `diffSchemas(before, after): FieldChange[]`

Lower-level structural diff, if you want the raw list of changes without
prose (e.g. to build your own report or feed a different renderer).

### `parseSchema(text: string): ConfigSchema`

Parses a schema from a JSON or YAML string (YAML superset, so JSON works
too). Throws if the parsed value isn't a flat object.

### `noteForChange(change)` / `summarize(changes)` / `buildMarkdown(summary, notes)`

The building blocks `generateMigrationGuide` composes, exported in case you
want to filter changes, reorder them, or render your own document shape.

## CLI

```
confmigrate <before-schema.json|yaml> <after-schema.json|yaml>
```

Prints the generated migration guide as markdown to stdout. Example:

```
confmigrate examples/before.schema.json examples/after.schema.json
```

See `examples/migration-guide.md` for the exact output produced by that
command against the example fixtures in this repo.

## Schema file format

Each schema file is a flat JSON or YAML object mapping field name to field
definition:

```json
{
  "timeout": {
    "type": "number",
    "required": false,
    "default": 30,
    "description": "Request timeout in seconds."
  }
}
```

Only `type` is required on each field definition. `required`, `default`,
and `description` are optional.
