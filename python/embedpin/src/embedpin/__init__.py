"""embedpin: catches silent embedding-model/version mismatches in vector
index collections before they corrupt retrieval quality.
"""

from .models import Finding, Query, Record
from .scanner import check_records

__all__ = ["Finding", "Query", "Record", "check_records"]

__version__ = "0.1.0"
