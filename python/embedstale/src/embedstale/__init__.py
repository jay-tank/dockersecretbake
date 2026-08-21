"""embedstale: detect stale RAG embeddings via a source-document manifest."""

from .manifest import ManifestEntry, ManifestError, load_manifest
from .checker import Finding, check_manifest

__all__ = [
    "ManifestEntry",
    "ManifestError",
    "load_manifest",
    "Finding",
    "check_manifest",
]

__version__ = "0.1.0"
