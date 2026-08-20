from dataclasses import dataclass


@dataclass(frozen=True)
class Finding:
    """A single static-analysis finding."""

    file: str
    line: int
    code: str  # e.g. "FX001"
    message: str
