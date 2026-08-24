"""logtemplatedrift - detect drift between source-code log statements and an
exported log-template store (Drain3-style AIOps template stores)."""

from .checker import Finding, check_statement, check_statements
from .store import TemplateStore, TemplateStoreError, load_template_store
from .templater import LogStatement, extract_log_statements

__all__ = [
    "Finding",
    "check_statement",
    "check_statements",
    "TemplateStore",
    "TemplateStoreError",
    "load_template_store",
    "LogStatement",
    "extract_log_statements",
]

__version__ = "0.1.0"
