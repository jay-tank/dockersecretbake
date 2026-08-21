# Design details and gap analysis

## The gap

RAG (Retrieval-Augmented Generation) systems embed source documents into a
vector store so an LLM can retrieve relevant chunks at query time. A common,
under-discussed failure mode is **staleness**: a source document changes
(edited, corrected, deleted) but the vector store is never re-embedded, so
the LLM keeps answering from outdated content with no visible error. This
is documented in production RAG postmortems and engineering blogs as a
leading cause of "confidently wrong" RAG answers.

Existing tooling either:

- Lives *inside* a specific RAG framework (LlamaIndex, LangChain, etc.) as
  an internal incremental-sync mechanism, not a standalone, frameworkless
  CLI you can drop into any pipeline or CI job.
- Connects directly to a live vector database to compare indexed chunk
  hashes against source documents. `rag-staleness-check`, for example,
  supports pgvector, Qdrant, and Chroma, and requires database connection
  details, credentials, and per-engine column/table configuration.

Neither is the shape needed for a *lightweight, pre-ingestion or CI-time*
check that works no matter which vector store (or none yet) you use, and
that doesn't require wiring up a live database connection just to ask "did
any of my source docs change since I last embedded them?".

## What embedstale is

A small, dependency-light CLI that:

1. Reads a manifest file (JSON or YAML) your own ingestion pipeline writes,
   recording `{path: {hash, embedded_at}}` for every document it embeds.
2. Recomputes the current SHA-256 of each file on disk.
3. Reports mismatches (`ES001`), missing files (`ES002`), and optionally
   stale-by-age entries (`ES003`).

It has no dependency on any vector database client, embedding provider, or
RAG framework. The only required third-party dependency is PyYAML, to
support YAML manifests as an alternate format to JSON.

## Trust boundary (read this before relying on embedstale)

**embedstale cannot verify that the vector store actually reflects the
manifest.** It assumes the manifest is accurate -- that is, that whatever
hash and `embedded_at` timestamp is recorded for a document really was the
state of that document the last time it was (re-)embedded into the vector
store. If your ingestion pipeline writes the manifest *before* embedding
completes, writes it inconsistently, or a manifest entry is stale/wrong for
any reason unrelated to the source file changing, embedstale's findings
will be wrong in exactly the same way.

In other words: embedstale is a **staleness detector based on the
manifest's own bookkeeping**, not a live auditor of the vector index
itself. It answers "does this file still match what my manifest says was
last embedded?", not "does the vector store's actual content match this
file?". If you need the latter, you need a tool that queries your vector
store directly (see the README for how embedstale's approach differs from,
and can complement, that class of tool) -- or you need to trust that your
ingestion pipeline updates the manifest atomically with the embedding
write, which is a property embedstale cannot verify from outside.

## Design choices

- **SHA-256, not mtime.** Timestamps are unreliable across checkouts,
  clones, and CI cache restores; content hashing is the correct staleness
  signal, as reflected in production RAG freshness-checking practice.
- **JSON and YAML, not a bespoke format.** Both are trivial for an
  ingestion pipeline to emit alongside whatever embedding logic it already
  has; no new format to learn.
- **`--max-age-days` is opt-in and off by default.** A document that
  hasn't changed doesn't need re-embedding on correctness grounds; treating
  "hasn't been touched in a while" as an error by default would be noisy
  and wrong for plenty of legitimately-stable documents. It's offered as a
  softer hygiene signal for teams that want periodic re-embedding cadences.
- **ES002 is a warning, not a blocker.** A manifest entry whose file is
  gone could mean the vector store now answers from deleted content
  (concerning), or it could just mean the file was legitimately renamed or
  moved without the manifest being updated yet (much less concerning, and
  common during refactors). Treating it as a warning by default, escalated
  via `--strict`, reflects that uncertainty honestly rather than guessing.
- **Exit codes mirror common linter conventions**: `0` clean, `1` findings
  (blocker, or warning with `--strict`), `2` usage error -- so embedstale
  slots into CI the same way any other static-analysis gate would.

## Known limitations (v0.1)

- No support for chunk-level staleness (i.e. re-chunking strategy changes,
  chunk overlap changes) -- only whole-document content hash comparison.
- No built-in manifest *generation* -- embedstale is a checker, not an
  ingestion tool; you're expected to have your own pipeline write the
  manifest as part of its embedding step.
- No glob/wildcard manifest entries; every tracked file must have an
  explicit manifest entry.
- Binary files are hashed byte-for-byte like any other file (no special
  handling of e.g. PDF text extraction reproducibility -- if your ingestion
  pipeline extracts text from a PDF before embedding and the manifest hash
  is of the extracted text rather than the raw PDF bytes, you must hash and
  record whatever your pipeline actually embeds, consistently).
