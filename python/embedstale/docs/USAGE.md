# Usage

## Installation

```bash
pip install embedstale
```

Or for local development:

```bash
pip install -e ".[dev]"
```

## Command-line reference

```
usage: embedstale [-h] [--base-dir BASE_DIR] [--max-age-days N] [--strict] [--json] manifest

positional arguments:
  manifest              path to the manifest file (JSON or YAML)

options:
  -h, --help            show this help message and exit
  --base-dir BASE_DIR   directory that manifest paths are resolved against
                        (default: the manifest file's own directory)
  --max-age-days N      opt-in: also flag (ES003, warning) entries whose
                        'embedded_at' is older than N days, even if the
                        content hash still matches
  --strict              also exit non-zero (1) when only warnings
                        (ES002/ES003) are present
  --json                emit findings as JSON instead of human-readable text
```

## Manifest schema

The manifest is a JSON or YAML object. Each top-level key is a path to a
source document, resolved relative to the manifest's own directory (or
`--base-dir`, if given). Each value is an object with:

| Field         | Required | Type   | Description |
|---------------|----------|--------|--------------|
| `hash`        | yes      | string | `sha256:<64 lowercase hex chars>` -- the content hash of the file at the time it was embedded. |
| `embedded_at` | no       | string | ISO-8601 timestamp of when the file was embedded. Only used by `--max-age-days`. |

### JSON example

```json
{
  "docs/api.md": {
    "hash": "sha256:2b200130d64f388ae388cd117b89bc164da3ba9603a023074184a4a38ac6abc0",
    "embedded_at": "2026-01-01T00:00:00Z"
  },
  "docs/faq.md": {
    "hash": "sha256:91c810561917c450721198caa4cd927e4136046e96fd054c821bebc1ef1df5d7",
    "embedded_at": "2026-01-03T12:30:00Z"
  }
}
```

### YAML example

```yaml
docs/api.md:
  hash: "sha256:2b200130d64f388ae388cd117b89bc164da3ba9603a023074184a4a38ac6abc0"
  embedded_at: "2026-01-01T00:00:00Z"
docs/faq.md:
  hash: "sha256:91c810561917c450721198caa4cd927e4136046e96fd054c821bebc1ef1df5d7"
  embedded_at: "2026-01-03T12:30:00Z"
```

Both `.yaml` and `.yml` extensions are treated as YAML; any other extension
(including `.json` or no recognized extension) is parsed as JSON.

## Generating the hash yourself

To compute the hash embedstale expects for a file, e.g. to hand-write or
debug a manifest entry:

```bash
python3 -c "import hashlib,sys; print('sha256:' + hashlib.sha256(open(sys.argv[1],'rb').read()).hexdigest())" docs/api.md
```

Your ingestion pipeline should compute this the same way -- whole-file
bytes, SHA-256 -- and write it into the manifest immediately after (or as
part of) each embedding run.

## Findings reference

### ES001 -- content changed since last embedded (blocker)

The file's current SHA-256 does not match the manifest's recorded hash.
The vector store is serving stale content for this document until it is
re-embedded and the manifest is updated.

### ES002 -- source file missing (warning)

A manifest entry's path does not exist on disk. Either the file was
deleted (and the vector store may still answer from its now-gone content),
or it was moved/renamed and the manifest simply hasn't caught up. Because
embedstale can't tell these apart, this is a warning by default; pass
`--strict` to treat it as a failure.

### ES003 -- stale by age (warning, opt-in)

Only emitted when `--max-age-days N` is passed. The file's hash still
matches the manifest (content hasn't changed), but its `embedded_at` is
older than N days. This is a softer signal for teams that want periodic
re-embedding regardless of content changes (e.g. to pick up an updated
embedding model). Off by default; entries without an `embedded_at` field
are never flagged this way.

## Exit codes

| Code | Meaning |
|------|---------|
| 0    | No findings, or only warnings without `--strict`. |
| 1    | At least one ES001 blocker, or a warning present with `--strict`. |
| 2    | Usage error: manifest file not found or failed to parse. |

## JSON output

```bash
embedstale manifest.json --json
```

```json
{
  "manifest": "manifest.json",
  "findings": [
    {
      "code": "ES001",
      "level": "blocker",
      "path": "docs/api.md",
      "message": "content changed since last embedded (manifest=sha256:..., current=sha256:...); the vector store is stale for this document"
    }
  ],
  "summary": {
    "blockers": 1,
    "warnings": 0
  }
}
```

## CI integration example

```yaml
- name: Check RAG embedding freshness
  run: |
    pip install embedstale
    embedstale rag/manifest.json --strict
```

## Trust boundary

embedstale checks the manifest's bookkeeping against the files on disk. It
does not connect to your vector database and cannot verify the vector
store's actual contents match either the manifest or the files. See
[DETAILS.md](../DETAILS.md#trust-boundary-read-this-before-relying-on-embedstale)
for the full explanation.
