"""agentmemorytaintgap - flag untrusted content persisted into agent long-term memory."""

from .scanner import scan_file, scan_source, Finding

__all__ = ["scan_file", "scan_source", "Finding"]

__version__ = "0.1.0"
