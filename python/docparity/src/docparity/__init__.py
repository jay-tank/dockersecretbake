"""docparity - detect drift between a function's docstring and its real signature."""

from .scanner import scan_file, scan_source, Finding

__all__ = ["scan_file", "scan_source", "Finding"]

__version__ = "0.1.0"
