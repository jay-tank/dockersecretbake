#!/usr/bin/env node
import { readFileSync, statSync, readdirSync } from "node:fs";
import { resolve } from "node:path";
import { checkDrift } from "./checkDrift.js";

function collectFiles(patterns: string[]): string[] {
  // Minimal glob-free file collection: accept explicit file paths and
  // directories (recursed for .ts/.tsx), no dependency on a glob library.
  const results: string[] = [];
  for (const pattern of patterns) {
    walk(pattern, results);
  }
  return results;
}

function walk(path: string, results: string[]): void {
  let stat;
  try {
    stat = statSync(path);
  } catch {
    return;
  }
  if (stat.isDirectory()) {
    for (const entry of readdirSync(path)) {
      if (entry === "node_modules" || entry === "dist" || entry.startsWith(".")) continue;
      walk(`${path}/${entry}`, results);
    }
  } else if (stat.isFile() && (path.endsWith(".ts") || path.endsWith(".tsx")) && !path.endsWith(".d.ts")) {
    results.push(path);
  }
}

function main(): void {
  const args = process.argv.slice(2);
  const command = args[0];

  if (command !== "check" || args.length < 2) {
    console.error("Usage: schemadrift check <file-or-dir> [more files/dirs...]");
    process.exit(2);
  }

  const targets = args.slice(1);
  const files = collectFiles(targets);

  if (files.length === 0) {
    console.error("schemadrift: no .ts files found in the given paths");
    process.exit(2);
  }

  const sources = files.map((f) => ({ fileName: resolve(f), text: readFileSync(f, "utf8") }));
  const result = checkDrift(sources);

  if (result.reports.length === 0) {
    console.log(`schemadrift: checked ${result.pairsChecked} schema/type pair(s), no drift found.`);
    process.exit(0);
  }

  for (const report of result.reports) {
    console.log(`\n${report.file}`);
    console.log(`  ${report.schemaName} <-> ${report.typeName}`);
    for (const v of report.violations) {
      console.log(`    - ${formatViolation(v)}`);
    }
  }

  console.log(
    `\nschemadrift: found drift in ${result.reports.length} of ${result.pairsChecked} schema/type pair(s).`
  );
  process.exit(1);
}

function formatViolation(v: ReturnType<typeof checkDrift>["reports"][number]["violations"][number]): string {
  switch (v.kind) {
    case "missing-in-schema":
      return `${v.path}: present in interface (${v.interfaceType}) but missing from schema`;
    case "missing-in-interface":
      return `${v.path}: present in schema (${v.schemaType}) but missing from interface`;
    case "optional-mismatch":
      return `${v.path}: optional mismatch — schema optional=${v.schemaOptional}, interface optional=${v.interfaceOptional}`;
    case "type-mismatch":
      return `${v.path}: type mismatch — schema=${v.schemaType}, interface=${v.interfaceType}`;
  }
}

main();
