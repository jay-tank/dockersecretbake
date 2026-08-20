# embedpin

Catches silent embedding-model/version/dimension mismatches in vector
index collections before they corrupt retrieval quality.

Vector databases never error when you mix embeddings from different
models (or different versions/snapshots of the same model) in one
collection, or when a query embedding was produced by a model that no
longer matches what's actually stored. Similarity search just silently
returns worse neighbors — a slow, hard-to-diagnose quality regression
instead of a crash. This is one of the most common real-world RAG
incidents (upgrade the embedding model in the ingestion pipeline, forget
to re-index everything) and no dedicated tool checks for it today —
coverage is either advice blog posts/Medium writeups or generic data-drift
platforms (Evidently, WhyLabs) built for tabular ML feature drift, not
this specific vector-identity check.

`embedpin` never touches the vector floats themselves — only the
identity metadata (`model_id`, `model_version`, `dim`) every serious
vector-store deployment should already be attaching to each record.

## Quick start

```bash
pip install embedpin
```

```python
from embedpin import Record, Query, check_records

records = [
    Record(id="doc-1", model_id="text-embedding-3-small", dim=1536),
    Record(id="doc-2", model_id="text-embedding-3-small", dim=1536),
    Record(id="doc-3", model_id="text-embedding-ada-002", dim=1536),
]

findings = check_records(records)
for f in findings:
    print(f.message)
```

```
EMB002: mixed embedding model/version identities (text-embedding-3-small,
text-embedding-ada-002) found in the same collection -- vectors from
different models define different coordinate spaces, so distances between
them are not comparable even when dimensions happen to match.
```

## CLI

```bash
embedpin check manifest.jsonl
embedpin check manifest.jsonl --query-model-id text-embedding-ada-002 --query-dim 1536
```

`manifest.jsonl` is one JSON object per line:

```json
{"id": "doc-1", "model_id": "text-embedding-3-small", "dim": 1536, "model_version": "2024-01"}
```

Exit code is `1` when findings exist, `0` otherwise, `2` on a malformed
manifest — safe to drop straight into a CI/ingestion-pipeline gate.

Zero runtime dependencies.

## v0.1 scope

Three checks, all metadata-only and deterministic:

- **EMB001** — dimension mismatch between records in a collection, or
  between a query embedding and the collection.
- **EMB002** — more than one distinct `(model_id, model_version)` pair
  present among a collection's stored records.
- **EMB003** — a query embedding's `(model_id, model_version)` differs
  from the collection's dominant (majority) stored model.

A single-model collection with no query, or a query that matches the
collection's model exactly, never produces a finding — see
[DETAILS.md](DETAILS.md) for the full false-positive-avoidance design.

Not in scope for v0.1: reading directly from a live vector database
(Pinecone/Chroma/Weaviate/etc.) — you supply the metadata, either from
your own export or by wrapping your ingestion/query code (see
[docs/USAGE.md](docs/USAGE.md) for integration patterns); computing
embeddings or comparing vector values themselves; a re-index
recommendation/automation feature.

See [DETAILS.md](DETAILS.md) for the full design and
[docs/USAGE.md](docs/USAGE.md) for the complete API/CLI reference.

## Examples

See [examples/](examples/) for a clean collection and a collection with a
model-mismatch finding.

## License

MIT
