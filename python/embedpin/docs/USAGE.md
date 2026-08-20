# embedpin — Usage Reference

## Library API

```python
from embedpin import Record, Query, Finding, check_records
```

### `Record`

```python
Record(id: str, model_id: str, dim: int, model_version: str | None = None)
```

One stored vector's identity metadata. `id` is only used for reporting
(which records are affected). `embedpin` never needs the vector's actual
float values.

### `Query`

```python
Query(model_id: str, dim: int, model_version: str | None = None)
```

The identity metadata of a live query embedding, to check against a
collection's stored records.

### `check_records(records: list[Record], query: Query | None = None) -> list[Finding]`

Runs all three checks (EMB001, EMB002, EMB003) and returns every
finding. Returns `[]` when the collection (and query, if given) is
fully consistent.

### `Finding`

```python
Finding(code: str, message: str, record_ids: tuple[str, ...] = ())
```

`record_ids` lists the specific stored records that are the
minority/outlier for that finding (empty for EMB003, which is about the
query rather than any specific stored record).

## Integration patterns

### Pre-flight gate before writing to your vector store

```python
from embedpin import Record, check_records

def before_upsert(new_vectors, existing_vectors_metadata):
    records = [
        Record(id=v["id"], model_id=v["model_id"], dim=v["dim"],
               model_version=v.get("model_version"))
        for v in existing_vectors_metadata + new_vectors
    ]
    findings = check_records(records)
    if findings:
        raise RuntimeError(
            "refusing to write: " + "; ".join(f.message for f in findings)
        )
```

### Checking a live query against your index before searching

```python
from embedpin import Query, check_records

def before_search(collection_records, query_model_id, query_dim):
    findings = check_records(
        collection_records,
        query=Query(model_id=query_model_id, dim=query_dim),
    )
    if any(f.code == "EMB003" for f in findings):
        log.warning("query/collection embedding model mismatch detected")
```

### Exporting a manifest from your vector DB for periodic audits

Most vector-DB clients let you list/scroll all records with metadata.
Write one JSON object per line, then run the CLI:

```python
import json

with open("manifest.jsonl", "w") as fh:
    for record in my_vector_db_client.iter_all(collection):
        fh.write(json.dumps({
            "id": record.id,
            "model_id": record.metadata["model_id"],
            "dim": len(record.vector),
            "model_version": record.metadata.get("model_version"),
        }) + "\n")
```

```bash
embedpin check manifest.jsonl
```

## CLI reference

```
embedpin check <manifest.jsonl> [options]
```

| Flag | Description |
|---|---|
| `--query-model-id MODEL` | Model id used to produce a live query embedding (requires `--query-dim`) |
| `--query-dim N` | Dimensionality of the live query embedding (requires `--query-model-id`) |
| `--query-model-version V` | Optional version tag for the query embedding's model |
| `--json` | Output findings as JSON instead of text |

**Manifest format** — one JSON object per line:

```json
{"id": "doc-1", "model_id": "text-embedding-3-small", "dim": 1536, "model_version": "2024-01"}
```

`id`, `model_id`, and `dim` are required; `model_version` is optional.

**Exit codes**: `0` no findings, `1` findings present, `2` malformed or
missing manifest / invalid flag combination.
