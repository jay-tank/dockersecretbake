#!/usr/bin/env node
import { analyze, UsageError } from "./analyze.js";
import { AnalyzeResult, Finding } from "./types.js";

interface ParsedArgs {
  specPath: string | null;
  sourceDir: string | null;
  ignorePaths: string[];
  json: boolean;
  strict: boolean;
  help: boolean;
}

class ArgError extends Error {}

function parseArgs(argv: string[]): ParsedArgs {
  const positional: string[] = [];
  const ignorePaths: string[] = [];
  let json = false;
  let strict = false;
  let help = false;

  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    if (arg === "--json") {
      json = true;
    } else if (arg === "--strict") {
      strict = true;
    } else if (arg === "--help" || arg === "-h") {
      help = true;
    } else if (arg === "--ignore-path") {
      const value = argv[++i];
      if (value === undefined) {
        throw new ArgError("--ignore-path requires a value");
      }
      ignorePaths.push(value);
    } else if (arg.startsWith("--ignore-path=")) {
      ignorePaths.push(arg.slice("--ignore-path=".length));
    } else if (arg.startsWith("-")) {
      throw new ArgError(`Unknown flag: ${arg}`);
    } else {
      positional.push(arg);
    }
  }

  return {
    specPath: positional[0] ?? null,
    sourceDir: positional[1] ?? null,
    ignorePaths,
    json,
    strict,
    help,
  };
}

const HELP_TEXT = `apispeccodedrift - cross-reference an OpenAPI spec against actual Express routes

Usage:
  apispeccodedrift <spec-file> <source-dir> [options]

Options:
  --ignore-path <glob>  Exclude routes matching this glob from AS002 (repeatable).
  --json                Output findings as JSON instead of human-readable text.
  --strict              Also exit non-zero (1) when only AS002 warnings are present.
  -h, --help            Show this help text.

Exit codes:
  0  clean (no findings, or only AS002 warnings without --strict)
  1  at least one AS001 blocker finding (or an AS002 warning with --strict)
  2  usage error (spec file not found/unparseable, source dir not found,
     or no source files found)

See DETAILS.md for the full honest scope boundary.
`;

export function run(argv: string[]): number {
  let args: ParsedArgs;
  try {
    args = parseArgs(argv);
  } catch (err) {
    if (err instanceof ArgError) {
      process.stderr.write(`${err.message}\n\n${HELP_TEXT}`);
      return 2;
    }
    throw err;
  }

  if (args.help) {
    process.stdout.write(HELP_TEXT);
    return 0;
  }

  if (!args.specPath || !args.sourceDir) {
    process.stderr.write(`Both <spec-file> and <source-dir> are required.\n\n${HELP_TEXT}`);
    return 2;
  }

  let result: AnalyzeResult;
  try {
    result = analyze({
      specPath: args.specPath,
      sourceDir: args.sourceDir,
      ignorePaths: args.ignorePaths,
    });
  } catch (err) {
    if (err instanceof UsageError) {
      process.stderr.write(`${err.message}\n`);
      return 2;
    }
    process.stderr.write(`Error analyzing: ${(err as Error).message}\n`);
    return 2;
  }

  const blockers = result.findings.filter((f) => f.rule === "AS001");
  const warnings = result.findings.filter((f) => f.rule === "AS002");

  if (args.json) {
    process.stdout.write(
      JSON.stringify(
        {
          filesScanned: result.filesScanned,
          specOperationCount: result.specOperations.length,
          routeCount: result.routeRegistrations.length,
          findings: result.findings,
          blockerCount: blockers.length,
          warningCount: warnings.length,
        },
        null,
        2,
      ) + "\n",
    );
  } else {
    printHumanReadable(result);
  }

  if (blockers.length > 0) return 1;
  if (args.strict && warnings.length > 0) return 1;
  return 0;
}

function printHumanReadable(result: AnalyzeResult): void {
  const { findings } = result;

  if (findings.length === 0) {
    process.stdout.write(
      `apispeccodedrift: scanned ${result.filesScanned} file(s), ` +
        `${result.specOperations.length} spec operation(s), ` +
        `${result.routeRegistrations.length} route(s) found — no findings.\n`,
    );
    return;
  }

  const as001 = findings.filter((f: Finding) => f.rule === "AS001");
  const as002 = findings.filter((f: Finding) => f.rule === "AS002");

  if (as001.length > 0) {
    process.stdout.write("In spec but not in code:\n");
    for (const f of as001) {
      process.stdout.write(`  error    AS001  ${f.message}\n`);
    }
    process.stdout.write("\n");
  }

  if (as002.length > 0) {
    process.stdout.write("In code but not in spec:\n");
    for (const f of as002) {
      process.stdout.write(`  warning  AS002  ${f.message}\n`);
    }
    process.stdout.write("\n");
  }

  process.stdout.write(
    `apispeccodedrift: scanned ${result.filesScanned} file(s), ` +
      `${result.specOperations.length} spec operation(s), ` +
      `${result.routeRegistrations.length} route(s) found, ` +
      `${as001.length} blocker(s), ${as002.length} warning(s).\n`,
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
