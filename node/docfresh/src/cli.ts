#!/usr/bin/env node
import { readFileSync, existsSync } from "node:fs";
import { resolve } from "node:path";
import { checkDocs } from "./checkDocs.js";
import type { PackageJsonLike } from "./types.js";

interface CliArgs {
  docsPath: string;
  packagePath: string;
  help: boolean;
}

function parseArgs(argv: string[]): CliArgs {
  let docsPath = "README.md";
  let packagePath = "package.json";
  let help = false;

  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    if (arg === "--help" || arg === "-h") {
      help = true;
    } else if (arg === "--package" || arg === "-p") {
      packagePath = argv[++i];
    } else if (!arg.startsWith("-")) {
      docsPath = arg;
    }
  }

  return { docsPath, packagePath, help };
}

const HELP_TEXT = `docfresh — flag stale npm-script references in your docs

Usage:
  docfresh [docsPath] [--package <path>]

Arguments:
  docsPath           Path to the docs/markdown file to check (default: README.md)

Options:
  -p, --package <path>  Path to package.json to cross-reference (default: package.json)
  -h, --help             Show this help message

Exit codes:
  0  no stale references found
  1  stale references found
  2  input error (file not found, invalid JSON, etc.)
`;

export function run(argv: string[]): number {
  const args = parseArgs(argv);

  if (args.help) {
    process.stdout.write(HELP_TEXT);
    return 0;
  }

  const docsPath = resolve(process.cwd(), args.docsPath);
  const packagePath = resolve(process.cwd(), args.packagePath);

  if (!existsSync(docsPath)) {
    process.stderr.write(`docfresh: docs file not found: ${docsPath}\n`);
    return 2;
  }
  if (!existsSync(packagePath)) {
    process.stderr.write(`docfresh: package.json not found: ${packagePath}\n`);
    return 2;
  }

  let docsContent: string;
  let packageJson: PackageJsonLike;
  try {
    docsContent = readFileSync(docsPath, "utf8");
  } catch (err) {
    process.stderr.write(`docfresh: failed to read ${docsPath}: ${(err as Error).message}\n`);
    return 2;
  }
  try {
    packageJson = JSON.parse(readFileSync(packagePath, "utf8"));
  } catch (err) {
    process.stderr.write(`docfresh: failed to parse ${packagePath}: ${(err as Error).message}\n`);
    return 2;
  }

  const violations = checkDocs(docsContent, packageJson);

  if (violations.length === 0) {
    process.stdout.write(`docfresh: no stale references found in ${args.docsPath}\n`);
    return 0;
  }

  process.stdout.write(
    `docfresh: found ${violations.length} stale reference(s) in ${args.docsPath}\n\n`,
  );
  for (const violation of violations) {
    process.stdout.write(`  ${args.docsPath}:${violation.line}  ${violation.message}\n`);
  }
  process.stdout.write("\n");
  return 1;
}

const isMainModule = process.argv[1] && resolve(process.argv[1]) === resolve(new URL(import.meta.url).pathname);
if (isMainModule) {
  process.exitCode = run(process.argv.slice(2));
}
