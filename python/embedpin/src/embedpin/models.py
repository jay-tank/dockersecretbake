from dataclasses import dataclass
from typing import Optional


@dataclass(frozen=True)
class Record:
    """One stored vector's identity metadata (not the vector values
    themselves -- embedpin never needs the raw floats).

    ``id`` -- the vector/record id in the collection (for reporting only).
    ``model_id`` -- the name of the embedding model that produced this
      vector, e.g. ``"text-embedding-3-small"``.
    ``model_version`` -- an optional version/snapshot tag for that model,
      e.g. ``"2024-01"``. Two records with the same ``model_id`` but
      different ``model_version`` are still treated as a mismatch, since
      most providers do not guarantee a stable coordinate space across
      model revisions.
    ``dim`` -- the vector's dimensionality.
    """

    id: str
    model_id: str
    dim: int
    model_version: Optional[str] = None


@dataclass(frozen=True)
class Query:
    """The embedding model/version/dimension a live query vector was
    produced with, to be checked against a collection's stored records."""

    model_id: str
    dim: int
    model_version: Optional[str] = None


@dataclass(frozen=True)
class Finding:
    """A single embedpin finding."""

    code: str  # e.g. "EMB001"
    message: str
    record_ids: tuple[str, ...] = ()
