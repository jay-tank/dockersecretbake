import { resolve } from "node:path";
import { scanEntryPointExports } from "./exportScanner.js";
import { isDocumented } from "./docMatcher.js";
import { loadDocSources } from "./docSources.js";
import { AnalyzeResult, Finding } from "./types.js";

export interface AnalyzeOptions {
  entryFile: string;
  readmePath?: string;
  docsDir?: string;
}

/**
 * Runs the full orphanexport analysis: enumerate the entry point's exported
 * symbols, load the documentation text (README.md by default, plus
 * --docs-dir if given), and flag OE001 for every export whose name is
 * documented nowhere in that text.
 */
export function analyze(options: AnalyzeOptions): AnalyzeResult {
  const entryFile = resolve(options.entryFile);
  const exportedSymbols = scanEntryPointExports(entryFile);
  const docSources = loadDocSources({
    entryFile,
    readmePath: options.readmePath,
    docsDir: options.docsDir,
  });

  const findings: Finding[] = [];
  for (const symbol of exportedSymbols) {
    if (isDocumented(symbol.name, docSources.text)) continue;
    findings.push({
      rule: "OE001",
      severity: "warning",
      name: symbol.name,
      kind: symbol.kind,
      line: symbol.line,
      file: entryFile,
      message: `Exported ${symbol.kind} "${symbol.name}" (line ${symbol.line}) is not mentioned in any scanned documentation source.`,
    });
  }

  return {
    entryFile,
    readmeSources: docSources.filesRead,
    exportsChecked: exportedSymbols.length,
    findings,
  };
}
