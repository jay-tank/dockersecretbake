import json

from .models import Finding


def to_text(findings: list[Finding]) -> str:
    if not findings:
        return "fxguard: no findings."
    lines = [f"{f.file}:{f.line}: {f.code} {f.message}" for f in findings]
    lines.append(f"\nfxguard: {len(findings)} finding(s).")
    return "\n".join(lines)


def to_json(findings: list[Finding]) -> str:
    return json.dumps(
        [
            {"file": f.file, "line": f.line, "code": f.code, "message": f.message}
            for f in findings
        ],
        indent=2,
    )
