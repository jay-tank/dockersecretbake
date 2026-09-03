#!/usr/bin/env node
import { analyzeFiles } from "./index.js";
import { AnalyzeResult, Finding } from "./types.js";

interface ParsedArgs {
  patterns: string[];
  json: boolean;
  strict: boolean;
  help: boolean;
}

class UsageError extends Error {}

function parseArgs(argv: string[]): ParsedArgs {
  const patterns: string[] = [];
  let json = false;
  let strict = false;
  let help = false;

  for (const arg of argv) {
    if (arg === "--json") json = true;
    else if (arg === "--strict") strict = true;
    else if (arg === "--help" || arg === "-h") help = true;
    else if (arg.startsWith("-")) {
      throw new UsageError(`Unknown flag: ${arg}`);
    } else {
      patterns.push(arg);
    }
  }

  return { patterns, json, strict, help };
}

const HELP_TEXT = `middlewareordergap - detect Express routes registered before security middleware

Usage:
  middlewareordergap <file-or-glob...> [--json] [--strict]

Options:
  --json     Output findings as JSON instead of human-readable text.
  --strict   Also exit non-zero (1) when only MO002 warnings are present.
  -h, --help Show this help text.

Exit codes:
  0  clean (no findings, or only warnings without --strict)
  1  at least one MO001 blocker finding (or an MO002 warning with --strict)
  2  usage error (no files given, bad flag, no files matched, or no
     Express-shaped app/router found in any matched file)

Scope: single-file, source-order analysis of Express (or Express-shaped)
apps only. See DETAILS.md for the full honest scope boundary.
`;

export function run(argv: string[]): number {
  let args: ParsedArgs;
  try {
    args = parseArgs(argv);
  } catch (err) {
    if (err instanceof UsageError) {
      process.stderr.write(`${err.message}\n\n${HELP_TEXT}`);
      return 2;
    }
    throw err;
  }

  if (args.help) {
    process.stdout.write(HELP_TEXT);
    return 0;
  }

  if (args.patterns.length === 0) {
    process.stderr.write(`No files or globs given.\n\n${HELP_TEXT}`);
    return 2;
  }

  let results: AnalyzeResult[];
  try {
    results = analyzeFiles({ patterns: args.patterns, cwd: process.cwd() });
  } catch (err) {
    process.stderr.write(`Error analyzing files: ${(err as Error).message}\n`);
    return 2;
  }

  if (results.length === 0) {
    process.stderr.write(`No files matched: ${args.patterns.join(", ")}\n`);
    return 2;
  }

  if (results.every((r) => !r.expressAppFound)) {
    process.stderr.write(
      `No Express-shaped app/router calls (app.use/app.get/router.use/router.get, etc.) ` +
        `found in: ${args.patterns.join(", ")}\n`,
    );
    return 2;
  }

  const allFindings: Finding[] = results.flatMap((r) => r.findings);
  const blockers = allFindings.filter((f) => f.rule === "MO001");
  const warnings = allFindings.filter((f) => f.rule === "MO002");

  if (args.json) {
    process.stdout.write(
      JSON.stringify(
        {
          filesAnalyzed: results.length,
          findings: allFindings,
          blockerCount: blockers.length,
          warningCount: warnings.length,
        },
        null,
        2,
      ) + "\n",
    );
  } else {
    printHumanReadable(results, allFindings);
  }

  if (blockers.length > 0) return 1;
  if (args.strict && warnings.length > 0) return 1;
  return 0;
}

function printHumanReadable(results: AnalyzeResult[], allFindings: Finding[]): void {
  if (allFindings.length === 0) {
    process.stdout.write(`middlewareordergap: analyzed ${results.length} file(s), no findings.\n`);
    return;
  }

  for (const result of results) {
    if (result.findings.length === 0) continue;
    process.stdout.write(`${result.file}\n`);
    for (const finding of result.findings) {
      const tag = finding.severity === "blocker" ? "error" : "warning";
      process.stdout.write(
        `  ${finding.line}:${finding.column}  ${tag}  ${finding.rule}  ${finding.message}\n`,
      );
    }
    process.stdout.write("\n");
  }

  const blockers = allFindings.filter((f) => f.rule === "MO001").length;
  const warnings = allFindings.filter((f) => f.rule === "MO002").length;
  process.stdout.write(
    `middlewareordergap: analyzed ${results.length} file(s), ${blockers} blocker(s), ${warnings} warning(s).\n`,
  );
}

declare const require: { main?: unknown } | undefined;
declare const module: unknown;

const isMainModule =
  typeof require !== "undefined" && typeof module !== "undefined"
    ? require.main === module
    : import.meta.url === `file://${process.argv[1]}`;

if (isMainModule) {
  process.exitCode = run(process.argv.slice(2));
}
