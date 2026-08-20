# embedpin — Design Details

## Why this exists

Every mainstream vector database (Pinecone, Chroma, Weaviate, pgvector,
Qdrant, ...) will happily store vectors from any model into the same
collection/index and will happily run a similarity search against them —
there is no built-in guard rail. Two failure modes recur constantly in
production RAG/retrieval systems:

1. **Mixed-model collections.** Someone re-embeds part of a corpus with a
   new/cheaper/better model but doesn't re-embed the rest (a full
   re-index is expensive), leaving a collection with two incompatible
   coordinate spaces. Distances between an old-model vector and a
   new-model vector are meaningless even if the dimensions happen to
   match.
2. **Query/collection model drift.** The embedding model used at query
   time (in application code) gets upgraded independently of what was
   used to build the index. The query still returns *a* result — just a
   silently worse one — because nothing errors.

Verified via research at design time: this is a widely-documented,
named failure mode ("query-model mismatch", "embedding model version
drift") discussed across vector-DB vendor blogs and postmortem-style
writeups, but coverage is advice/blog-post level or folded into generic
ML-feature data-drift platforms (Evidently AI, WhyLabs) that are built
for tabular feature drift, not this specific vector-identity check. No
small, dedicated, dependency-free tool addresses it directly.

This is distinct from the two closest ideas already explored and
rejected in this workspace's research: "embedding-drift-over-time
monitoring at inference time" (statistical drift of vector distributions
over time, closer to Evidently-style tooling) and generic
feature-store train/serve skew (Feast/Databricks territory). `embedpin`
checks a categorical identity invariant (which model produced this
vector), not a statistical distribution.

## Detection approach

Purely metadata-based — `embedpin` never looks at vector values, only
at `(model_id, model_version, dim)` attached to each record. This keeps
it dependency-free and instant, and makes it usable as a pre-flight gate
in an ingestion pipeline (check before writing) or as an audit tool over
an exported manifest of what's already indexed.

Three checks, run together by `check_records()`:

- **EMB001 (dimension mismatch)** — more than one distinct `dim` value
  across stored records, or a query `dim` absent from the stored set.
  Reported against the majority dimension so the minority/outlier
  records are what's flagged.
- **EMB002 (mixed model identity)** — more than one distinct
  `(model_id, model_version)` pair across stored records. A `None`
  version is treated as its own identity, distinct from any given
  version string, since a missing version tag also cannot be assumed
  compatible with a tagged one.
- **EMB003 (query/collection mismatch)** — a supplied `Query`'s
  `(model_id, model_version)` differs from the collection's *dominant*
  (most common) stored identity. Compared against the dominant identity
  rather than "any" identity, so a large healthy collection with one
  already-flagged (by EMB002) stray record doesn't also spuriously
  double-flag every subsequent query.

### False-positive avoidance (the core design guarantee)

- A collection with a single `(model_id, model_version, dim)` used
  throughout, and no query supplied, produces zero findings.
- A query whose `(model_id, model_version, dim)` exactly matches a
  fully-consistent collection produces zero findings.
- An empty collection produces zero findings (nothing to compare).
- Majority-vote logic means one clearly-dominant model isn't flagged
  just because a handful of outliers exist — the outliers are what's
  reported, via `record_ids` on the finding.

## Architecture

- **`models.py`** — `Record` (stored-vector identity), `Query` (live
  query-vector identity), `Finding` (`code`, `message`, `record_ids`).
- **`scanner.py`** — `check_records(records, query=None)`: the three
  checks described above, using `collections.Counter` for majority-vote
  dimension/identity detection.
- **`render.py`** — human-readable (`to_text`) and JSON (`to_json`)
  rendering.
- **`cli.py`** — `embedpin check <manifest.jsonl>` (one JSON record per
  line), plus `--query-model-id`/`--query-dim`/`--query-model-version`
  to also check a live query; exits `1` if any finding, `2` on a
  malformed/missing manifest, `0` otherwise; `--json` output support.

## Package layout

Standard Python **src-layout**, matching `fxguard`/`disputeguard`:

```
embedpin/
  src/embedpin/   # importable package
  tests/          # test suite
  examples/       # copy-pasteable sample snippets + manifests
  docs/           # usage reference
```

## Testing

19 tests across `tests/test_scanner.py` (library) and `tests/test_cli.py`
(CLI, using real temp-file JSONL manifests):

- True positives: dimension mismatch, mixed model id, mixed model
  version with the same model id, query/collection model mismatch,
  query dimension absent from collection, query version mismatch with
  matching model id.
- False-positive avoidance: fully consistent collection (no query),
  fully consistent collection with a matching query, matching versions
  across all records, empty collection, majority-vote correctness
  (outlier flagged, not the majority).
- CLI: clean/mismatched manifests, `--json` output, query flags, missing
  manifest file, malformed JSON line, missing required field, and the
  `--query-model-id`/`--query-dim` pairing requirement.

## Explicitly out of scope for v0.1

- Reading directly from a live vector database client (Pinecone, Chroma,
  Weaviate, Qdrant, pgvector, ...) — v0.1 takes plain Python `Record`
  objects or a JSONL manifest; wiring up a specific vendor SDK is a
  per-integration follow-up, not a core-library concern.
- Computing embeddings or comparing the actual vector float values
  (e.g. detecting near-duplicate vectors, statistical distribution
  drift over time) — this is a pure identity-metadata check.
- Any automated re-index/remediation action — `embedpin` only reports
  findings.
- Multi-collection / cross-index comparison — v0.1 checks one
  collection (one manifest) at a time.
