"""llmfallbackgap - detect LLM calls with no cross-provider fallback."""

from .scanner import scan_file, scan_source, Finding, LF001, LF002

__all__ = ["scan_file", "scan_source", "Finding", "LF001", "LF002"]

__version__ = "0.1.0"
