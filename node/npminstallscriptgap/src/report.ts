import type { ScanResult } from "./types.js";

export function formatJson(result: ScanResult): string {
  return JSON.stringify(
    {
      projectDir: result.projectDir,
      packagesScanned: result.packagesScanned,
      directCount: result.directCount,
      transitiveCount: result.transitiveCount,
      entries: result.entries,
      findings: result.findings,
    },
    null,
    2
  );
}

export function formatText(result: ScanResult): string {
  const lines: string[] = [];
  lines.push(
    `npminstallscriptgap: scanned ${result.packagesScanned} installed package(s) under ${result.projectDir}`
  );

  if (result.entries.length === 0) {
    lines.push("no preinstall/install/postinstall scripts found.");
    return lines.join("\n");
  }

  const direct = result.entries.filter((e) => e.relationship === "direct");
  const transitive = result.entries.filter((e) => e.relationship === "transitive");

  lines.push("");
  lines.push(`Direct dependencies with install scripts (${direct.length}):`);
  if (direct.length === 0) {
    lines.push("  (none)");
  } else {
    for (const e of direct) {
      lines.push(`  [IS002] ${e.name}@${e.version} — ${e.scriptType}: ${e.command}`);
      lines.push(`          ${e.path}`);
    }
  }

  lines.push("");
  lines.push(`Transitive dependencies with install scripts (${transitive.length}):`);
  if (transitive.length === 0) {
    lines.push("  (none)");
  } else {
    for (const e of transitive) {
      lines.push(`  [IS001] ${e.name}@${e.version} — ${e.scriptType}: ${e.command}`);
      lines.push(`          ${e.path}`);
    }
  }

  const denylisted = result.findings.filter((f) => f.rule === "DENYLISTED");
  if (denylisted.length > 0) {
    lines.push("");
    lines.push(`Deny-listed packages found (${denylisted.length}):`);
    for (const f of denylisted) {
      lines.push(`  [DENYLISTED] ${f.entry.name}@${f.entry.version} — ${f.entry.scriptType}: ${f.entry.command}`);
    }
  }

  return lines.join("\n");
}
