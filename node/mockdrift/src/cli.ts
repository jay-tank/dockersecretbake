#!/usr/bin/env node
import { checkDrift } from "./checkDrift.js";
import { loadModule } from "./loadModule.js";
import type { DriftFinding } from "./types.js";

function printUsage(): void {
  console.error(
    "Usage: mockdrift <real-module-path> <mock-module-path> [--ignore a,b,c] [--strict-arity]",
  );
}

function formatFinding(f: DriftFinding): string {
  return `  [${f.kind}] ${f.message}`;
}

async function main(argv: string[]): Promise<number> {
  const positional: string[] = [];
  let ignore: string[] = [];
  let allowNarrowerArity = true;

  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    if (arg === "--ignore") {
      ignore = (argv[++i] ?? "").split(",").filter(Boolean);
    } else if (arg === "--strict-arity") {
      allowNarrowerArity = false;
    } else if (arg === "--help" || arg === "-h") {
      printUsage();
      return 0;
    } else {
      positional.push(arg);
    }
  }

  const [realPath, mockPath] = positional;
  if (!realPath || !mockPath) {
    printUsage();
    return 2;
  }

  const [realExports, mockExports] = await Promise.all([
    loadModule(realPath),
    loadModule(mockPath),
  ]);

  const findings = checkDrift(realExports, mockExports, {
    ignore,
    allowNarrowerArity,
  });

  if (findings.length === 0) {
    console.log(`mockdrift: no drift between ${realPath} and ${mockPath}`);
    return 0;
  }

  console.log(
    `mockdrift: ${findings.length} drift finding(s) between ${realPath} and ${mockPath}`,
  );
  for (const finding of findings) {
    console.log(formatFinding(finding));
  }
  return 1;
}

main(process.argv.slice(2)).then(
  (code) => process.exit(code),
  (err) => {
    console.error("mockdrift: error:", err instanceof Error ? err.message : err);
    process.exit(2);
  },
);
