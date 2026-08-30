#!/usr/bin/env node
import { existsSync } from "node:fs";
import { scan, UsageError } from "./scan.js";
import { loadDenyList } from "./denylist.js";
import { formatJson, formatText } from "./report.js";

interface ParsedArgs {
  projectDir?: string;
  json: boolean;
  strict: boolean;
  denyListPath?: string;
  help: boolean;
}

class ArgUsageError extends Error {}

function parseArgs(argv: string[]): ParsedArgs {
  const result: ParsedArgs = { json: false, strict: false, help: false };
  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    if (arg === "--json") {
      result.json = true;
    } else if (arg === "--strict") {
      result.strict = true;
    } else if (arg === "--help" || arg === "-h") {
      result.help = true;
    } else if (arg === "--deny-list") {
      result.denyListPath = argv[++i];
      if (!result.denyListPath) throw new ArgUsageError("--deny-list requires a file path argument");
    } else if (arg.startsWith("-")) {
      throw new ArgUsageError(`Unknown flag: ${arg}`);
    } else if (!result.projectDir) {
      result.projectDir = arg;
    } else {
      throw new ArgUsageError(`Unexpected extra argument: ${arg}`);
    }
  }
  return result;
}

const HELP_TEXT = `npminstallscriptgap - flag installed dependencies with preinstall/install/postinstall scripts

Usage:
  npminstallscriptgap <project-dir> [--deny-list <file>] [--json] [--strict]

Options:
  --deny-list <file>  Path to a file of package names (one per line, "#" comments
                       allowed) that always fail the scan when found with an
                       install script, regardless of --strict. No list ships
                       by default.
  --json               Output findings as JSON instead of human-readable text.
  --strict             Exit 1 if any IS001 or IS002 finding exists.
  --help, -h           Show this help text.

Exit codes:
  0  report-only mode (default) with no deny-listed hits
  1  a deny-listed package was found, or --strict was passed and findings exist
  2  usage error (project directory or its node_modules/ not found)
`;

function main(): void {
  let args: ParsedArgs;
  try {
    args = parseArgs(process.argv.slice(2));
  } catch (err) {
    console.error(err instanceof Error ? err.message : String(err));
    console.error(HELP_TEXT);
    process.exit(2);
  }

  if (args.help || !args.projectDir) {
    console.log(HELP_TEXT);
    process.exit(args.projectDir ? 0 : 2);
  }

  let denyList: string[] = [];
  if (args.denyListPath) {
    if (!existsSync(args.denyListPath)) {
      console.error(`npminstallscriptgap: deny-list file not found: ${args.denyListPath}`);
      process.exit(2);
    }
    try {
      denyList = loadDenyList(args.denyListPath);
    } catch (err) {
      console.error(`npminstallscriptgap: could not read deny-list file: ${err instanceof Error ? err.message : String(err)}`);
      process.exit(2);
    }
  }

  let result: ReturnType<typeof scan>;
  try {
    result = scan({ projectDir: args.projectDir, denyList });
  } catch (err) {
    if (err instanceof UsageError) {
      console.error(`npminstallscriptgap: ${err.message}`);
      process.exit(2);
    }
    console.error(`npminstallscriptgap: unexpected error: ${err instanceof Error ? err.message : String(err)}`);
    process.exit(2);
    return;
  }

  if (args.json) {
    console.log(formatJson(result));
  } else {
    console.log(formatText(result));
  }

  const hasDenylisted = result.findings.some((f) => f.rule === "DENYLISTED");
  const hasReportFindings = result.entries.length > 0;

  if (hasDenylisted) {
    process.exit(1);
  }
  if (args.strict && hasReportFindings) {
    process.exit(1);
  }
  process.exit(0);
}

main();
