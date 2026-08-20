#!/usr/bin/env node
import { resolve } from "node:path";
import { scanNodeModules } from "./scanNodeModules.js";

function main(): void {
  const args = process.argv.slice(2);
  const rootDir = resolve(args[0] ?? process.cwd());

  const result = scanNodeModules({ rootDir });

  if (result.findings.length === 0) {
    console.log(`dualguard: scanned ${result.packagesScanned} packages under ${rootDir} — no dual-package hazard risk found.`);
    process.exit(0);
  }

  console.log(`dualguard: scanned ${result.packagesScanned} packages under ${rootDir}\n`);
  for (const finding of result.findings) {
    console.log(`[${finding.severity.toUpperCase()}] ${finding.kind} — ${finding.packageName}`);
    console.log(`  ${finding.message}\n`);
  }

  const hasError = result.findings.some((f) => f.severity === "error");
  process.exit(hasError ? 1 : 0);
}

main();
