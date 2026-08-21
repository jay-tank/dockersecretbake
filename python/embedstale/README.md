# embedstale

A vector-DB-agnostic staleness checker for RAG (Retrieval-Augmented
Generation) pipelines.

Most hand-rolled RAG ingestion pipelines embed documents into a vector store
and never check back in on whether the *source* documents have changed
since. When a source file is edited after it was embedded, the vector store
keeps serving the old, now-outdated chunks to the LLM -- silently, with no
error anywhere. This is a well-documented RAG failure mode: stale
embeddings answering questions with stale information.

`embedstale` detects this by comparing a manifest file (which your
ingestion pipeline should already be maintaining, recording the content
hash of each document at the time it was embedded) against the current
content of those files on disk. No vector database connection, no
embedding-provider API key, no dependency on which vector store you use --
it works purely from a manifest plus files on disk, so it runs equally well
as a pre-ingestion sanity check or a CI gate.

## Install

```bash
pip install embedstale
```

## Quick start

```bash
embedstale manifest.json
```

```
[BLOCKER] ES001 docs/api.md: content changed since last embedded (manifest=sha256:2b20..., current=9f13...); the vector store is stale for this document
embedstale: 1 blocker(s), 0 warning(s)
```

Exit codes: `0` clean, `1` at least one `ES001` blocker (or a warning with
`--strict`), `2` usage error (manifest not found or unparseable).

## The manifest

`embedstale` does not embed anything itself -- it trusts a manifest file
that your own ingestion pipeline writes each time it embeds a document.
JSON or YAML, mapping a relative path to `{"hash": "sha256:...",
"embedded_at": "<ISO-8601>"}`:

```json
{
  "docs/api.md": {
    "hash": "sha256:2b200130d64f388ae388cd117b89bc164da3ba9603a023074184a4a38ac6abc0",
    "embedded_at": "2026-01-01T00:00:00Z"
  }
}
```

See [docs/USAGE.md](docs/USAGE.md) for the full schema and CLI reference.

## Findings

| Code  | Level   | Meaning |
|-------|---------|---------|
| ES001 | blocker | Current file content hash does not match the manifest -- the source changed since it was last embedded. |
| ES002 | warning | A manifest entry's file no longer exists on disk (deleted or moved). |
| ES003 | warning | Opt-in (`--max-age-days`): hash still matches, but `embedded_at` is older than N days. |

## How this differs from vector-DB "sync" features

Some managed vector platforms and DB-specific tools (e.g. staleness
checkers that connect directly to pgvector/Qdrant/Chroma) offer their own
drift detection by querying the live index. `embedstale` takes a different,
complementary approach: it needs no database connection, no credentials,
and no knowledge of which vector store you use. It works entirely from a
plain manifest file plus the source files on disk, which makes it usable
*before* ingestion even happens (a pre-flight check) and trivial to drop
into CI regardless of your vector store choice. The tradeoff is the trust
boundary documented in [DETAILS.md](DETAILS.md): it checks the manifest's
bookkeeping, not the live index itself.

## License

MIT, see [LICENSE](LICENSE).
