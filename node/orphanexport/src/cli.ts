#!/usr/bin/env node
import { existsSync, statSync } from "node:fs";
import { analyze } from "./analyze.js";

interface ParsedArgs {
  entryFile?: string;
  readmePath?: string;
  docsDir?: string;
  json: boolean;
  strict: boolean;
  help: boolean;
}

class UsageError extends Error {}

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
    } else if (arg === "--readme") {
      result.readmePath = argv[++i];
      if (!result.readmePath) throw new UsageError("--readme requires a path argument");
    } else if (arg === "--docs-dir") {
      result.docsDir = argv[++i];
      if (!result.docsDir) throw new UsageError("--docs-dir requires a path argument");
    } else if (arg.startsWith("-")) {
      throw new UsageError(`Unknown flag: ${arg}`);
    } else if (!result.entryFile) {
      result.entryFile = arg;
    } else {
      throw new UsageError(`Unexpected extra argument: ${arg}`);
    }
  }
  return result;
}

const HELP_TEXT = `orphanexport - flag entry point exports undocumented in README/docs

Usage:
  orphanexport <entry-point-file> [--readme <path>] [--docs-dir <dir>] [--json] [--strict]

Options:
  --readme <path>   Path to the README/markdown file to scan for mentions.
                     Defaults to README.md in the entry point's package root
                     (the nearest ancestor directory containing a package.json).
  --docs-dir <dir>  Also scan every .md file recursively under this directory.
  --json            Output findings as JSON instead of human-readable text.
  --strict          Exit 1 if any undocumented export (OE001) is found.
  --help, -h        Show this help text.

Exit codes:
  0  clean, or findings exist but --strict was not passed
  1  OE001 findings exist and --strict was passed
  2  usage error (entry point file not found / not parseable)
`;

function formatFinding(f: ReturnType<typeof analyze>["findings"][number]): string {
  return `  ${f.rule} [${f.kind}] "${f.name}" — line ${f.line} — not found in scanned docs`;
}

function main(): void {
  let args: ParsedArgs;
  try {
    args = parseArgs(process.argv.slice(2));
  } catch (err) {
    console.error(err instanceof Error ? err.message : String(err));
    console.error(HELP_TEXT);
    process.exit(2);
  }

  if (args.help || !args.entryFile) {
    console.log(HELP_TEXT);
    process.exit(args.entryFile ? 0 : 2);
  }

  if (!existsSync(args.entryFile) || !statSync(args.entryFile).isFile()) {
    console.error(`orphanexport: entry point file not found: ${args.entryFile}`);
    process.exit(2);
  }

  let result: ReturnType<typeof analyze>;
  try {
    result = analyze({
      entryFile: args.entryFile,
      readmePath: args.readmePath,
      docsDir: args.docsDir,
    });
  } catch (err) {
    console.error(`orphanexport: failed to parse entry point: ${err instanceof Error ? err.message : String(err)}`);
    process.exit(2);
    return;
  }

  if (args.json) {
    console.log(
      JSON.stringify(
        {
          entryFile: result.entryFile,
          docSources: result.readmeSources,
          exportsChecked: result.exportsChecked,
          findings: result.findings,
        },
        null,
        2
      )
    );
  } else {
    console.log(
      `orphanexport: checked ${result.exportsChecked} export(s) from ${result.entryFile}`
    );
    if (result.readmeSources.length === 0) {
      console.log("  warning: no documentation sources were found to scan");
    } else {
      console.log(`  docs scanned: ${result.readmeSources.join(", ")}`);
    }

    if (result.findings.length === 0) {
      console.log("orphanexport: no undocumented exports found.");
    } else {
      console.log(`\nUndocumented exports (${result.findings.length}):`);
      for (const finding of result.findings) {
        console.log(formatFinding(finding));
      }
    }
  }

  if (result.findings.length > 0 && args.strict) {
    process.exit(1);
  }
  process.exit(0);
}

main();
