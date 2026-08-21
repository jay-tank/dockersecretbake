"""Core staleness-checking logic."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timedelta, timezone
from pathlib import Path

from .hashing import compute_sha256
from .manifest import ManifestEntry

ES001 = "ES001"  # hash mismatch: content changed since last embedded (blocker)
ES002 = "ES002"  # source file listed in manifest no longer exists (warning)
ES003 = "ES003"  # embedded_at older than --max-age-days (warning, opt-in)

_LEVELS = {
    ES001: "blocker",
    ES002: "warning",
    ES003: "warning",
}


@dataclass(frozen=True)
class Finding:
    """A single staleness finding for one manifest entry."""

    code: str
    level: str
    path: str
    message: str

    def to_dict(self) -> dict:
        return {
            "code": self.code,
            "level": self.level,
            "path": self.path,
            "message": self.message,
        }

    def __str__(self) -> str:
        return f"[{self.level.upper()}] {self.code} {self.path}: {self.message}"


def _make(code: str, path: str, message: str) -> Finding:
    return Finding(code=code, level=_LEVELS[code], path=path, message=message)


def check_manifest(
    entries: dict[str, ManifestEntry],
    base_dir: Path,
    max_age_days: int | None = None,
    now: datetime | None = None,
) -> list[Finding]:
    """Check every manifest entry against the files on disk.

    Args:
        entries: parsed manifest entries, keyed by relative path.
        base_dir: directory that manifest paths are resolved against.
        max_age_days: if set, also emit ES003 for entries whose
            ``embedded_at`` is older than this many days (opt-in).
        now: clock override, primarily for tests.

    Returns:
        Findings in manifest iteration order. ES001/ES002 are mutually
        exclusive per entry (a missing file cannot also have a hash
        mismatch); ES003 can additionally be emitted alongside ES001.
    """
    findings: list[Finding] = []
    reference_time = now or datetime.now(timezone.utc)

    for path, entry in entries.items():
        target = base_dir / path

        if not target.is_file():
            findings.append(
                _make(
                    ES002,
                    path,
                    "listed in manifest but not found on disk (deleted or moved); "
                    "the vector store may still be serving content from this file",
                )
            )
            continue

        current_hash = compute_sha256(target)
        if current_hash != entry.hash:
            findings.append(
                _make(
                    ES001,
                    path,
                    f"content changed since last embedded (manifest={entry.hash}, "
                    f"current={current_hash}); the vector store is stale for this document",
                )
            )

        if max_age_days is not None and entry.embedded_at is not None:
            embedded_at = entry.embedded_at
            if embedded_at.tzinfo is None:
                embedded_at = embedded_at.replace(tzinfo=timezone.utc)
            age = reference_time - embedded_at
            if age > timedelta(days=max_age_days):
                findings.append(
                    _make(
                        ES003,
                        path,
                        f"last embedded {age.days} day(s) ago (embedded_at={entry.embedded_at.isoformat()}), "
                        f"exceeding --max-age-days={max_age_days}; consider re-embedding",
                    )
                )

    return findings
