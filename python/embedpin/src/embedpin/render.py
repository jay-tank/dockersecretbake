import json

from .models import Finding


def to_text(findings: list[Finding]) -> str:
    if not findings:
        return "embedpin: no findings."
    lines = []
    for f in findings:
        line = f.message
        if f.record_ids:
            shown = ", ".join(f.record_ids[:5])
            more = f" (+{len(f.record_ids) - 5} more)" if len(f.record_ids) > 5 else ""
            line += f" affected ids: {shown}{more}"
        lines.append(line)
    lines.append("")
    lines.append(f"embedpin: {len(findings)} finding(s).")
    return "\n".join(lines)


def to_json(findings: list[Finding]) -> str:
    return json.dumps(
        [
            {"code": f.code, "message": f.message, "record_ids": list(f.record_ids)}
            for f in findings
        ],
        indent=2,
    )
