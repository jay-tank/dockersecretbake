"""Deterministic checks over a vector collection's identity metadata.

embedpin never looks at the vector values themselves -- only at the
metadata every serious vector-store deployment should already be
attaching to each record (embedding model id, model version, dimension).
It flags the three silent failure modes that cost the most in production
because a vector similarity search never raises an error for them:

* EMB001 -- dimension mismatch: two stored records (or a record and the
  live query) disagree on vector dimensionality. This usually means two
  incompatible embedding models are mixed in the same index.
* EMB002 -- mixed model identity within a single collection: more than
  one distinct (model_id, model_version) pair is present among the
  stored records. Even same-dimension models from different vendors (or
  different snapshots of the same vendor model) define different
  coordinate spaces, so cosine/dot-product similarity across them is
  meaningless.
* EMB003 -- query/collection model mismatch: the live query embedding
  was produced by a different (model_id, model_version) than the
  collection's dominant (most common) model. This is the single most
  common real-world incident: an embedding model gets upgraded in the
  ingestion pipeline (or in application code) without a full re-index,
  and every query silently returns degraded, subtly-wrong neighbors
  instead of an error.
"""

from __future__ import annotations

from collections import Counter

from .models import Finding, Query, Record


def _identity(record: Record) -> tuple[str, str | None]:
    return (record.model_id, record.model_version)


def _identity_label(identity: tuple[str, str | None]) -> str:
    model_id, version = identity
    return f"{model_id}@{version}" if version else model_id


def check_records(records: list[Record], query: Query | None = None) -> list[Finding]:
    """Run all embedpin checks over a collection's records, optionally
    also checking a live query embedding against that collection.

    Returns an empty list when the collection (and query, if given) is
    fully consistent -- a single pinned model/version/dimension used
    throughout. This is a deliberate false-positive control: a
    single-model collection with no query, or a query that matches the
    collection's model exactly, never produces a finding.
    """
    findings: list[Finding] = []
    if not records:
        return findings

    # EMB001: dimension mismatch among stored records.
    dims = Counter(r.dim for r in records)
    if len(dims) > 1:
        majority_dim, _ = dims.most_common(1)[0]
        offenders = tuple(r.id for r in records if r.dim != majority_dim)
        dim_list = ", ".join(str(d) for d in sorted(dims))
        findings.append(
            Finding(
                code="EMB001",
                message=(
                    f"EMB001: mixed vector dimensions ({dim_list}) found in the "
                    f"same collection -- similarity search across differently "
                    f"sized vectors is invalid; this points to more than one "
                    f"embedding model writing into the same index."
                ),
                record_ids=offenders,
            )
        )

    # EMB002: mixed model identity among stored records.
    identities = Counter(_identity(r) for r in records)
    if len(identities) > 1:
        dominant_identity, _ = identities.most_common(1)[0]
        offenders = tuple(
            r.id for r in records if _identity(r) != dominant_identity
        )
        labels = ", ".join(sorted(_identity_label(i) for i in identities))
        findings.append(
            Finding(
                code="EMB002",
                message=(
                    f"EMB002: mixed embedding model/version identities ({labels}) "
                    f"found in the same collection -- vectors from different "
                    f"models define different coordinate spaces, so distances "
                    f"between them are not comparable even when dimensions "
                    f"happen to match."
                ),
                record_ids=offenders,
            )
        )

    # EMB003: query embedding model differs from the collection's dominant model.
    if query is not None:
        dominant_identity, dominant_count = identities.most_common(1)[0]
        query_identity = (query.model_id, query.model_version)

        if query.dim not in dims:
            findings.append(
                Finding(
                    code="EMB001",
                    message=(
                        f"EMB001: query vector dimension ({query.dim}) does not "
                        f"match any stored vector dimension "
                        f"({', '.join(str(d) for d in sorted(dims))}) in this "
                        f"collection -- the query embedding cannot be compared "
                        f"against this index at all."
                    ),
                )
            )

        if query_identity != dominant_identity:
            findings.append(
                Finding(
                    code="EMB003",
                    message=(
                        f"EMB003: query embedding was produced by "
                        f"'{_identity_label(query_identity)}', but this "
                        f"collection's dominant stored model is "
                        f"'{_identity_label(dominant_identity)}' "
                        f"({dominant_count}/{len(records)} records) -- "
                        f"retrieval will silently return degraded results "
                        f"instead of erroring."
                    ),
                )
            )

    return findings
