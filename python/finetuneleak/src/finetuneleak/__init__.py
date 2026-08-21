"""finetuneleak - scan LLM fine-tuning dataset files for PII/secrets before training."""

from .scanner import Finding, scan_csv_text, scan_jsonl_text

__all__ = ["Finding", "scan_jsonl_text", "scan_csv_text"]

__version__ = "0.1.0"
