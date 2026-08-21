"""helpdrift - diff a CLI tool's real --help output against its README usage block."""

from .diff import DiffResult, normalize, unified_diff_text
from .extractor import ExtractionResult, extract_usage_block
from .runner import RunResult, run_help

__all__ = [
    "DiffResult",
    "normalize",
    "unified_diff_text",
    "ExtractionResult",
    "extract_usage_block",
    "RunResult",
    "run_help",
]

__version__ = "0.1.0"
