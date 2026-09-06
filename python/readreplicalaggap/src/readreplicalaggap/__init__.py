"""readreplicalaggap: detect write-then-immediate-replica-read replication-lag bugs."""

from .scanner import Finding, scan_file, scan_source

__all__ = ["Finding", "scan_file", "scan_source"]

__version__ = "0.1.0"
