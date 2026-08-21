import { Project } from "ts-morph";
import { analyzeSourceFile } from "./detect.js";
import { AnalyzeResult, Finding } from "./types.js";

export { analyzeSourceFile } from "./detect.js";
export { findResolverMaps } from "./resolverMap.js";
export type { AnalyzeResult, Finding, FindingRule, FindingSeverity } from "./types.js";

export interface AnalyzeFilesOptions {
  /** Glob patterns (relative to cwd, or absolute) of files to analyze. */
  patterns: string[];
  cwd?: string;
}

/**
 * Analyzes a set of .ts/.js files for the GraphQL resolver N+1 shape
 * (GN001) and DataLoader-inside-resolver misuse (GN002).
 */
export function analyzeFiles(options: AnalyzeFilesOptions): AnalyzeResult[] {
  const project = new Project({
    useInMemoryFileSystem: false,
    skipAddingFilesFromTsConfig: true,
    compilerOptions: {
      allowJs: true,
      checkJs: false,
    },
  });

  project.addSourceFilesAtPaths(options.patterns.map((p) => resolvePattern(p, options.cwd)));

  const results: AnalyzeResult[] = [];
  for (const sourceFile of project.getSourceFiles()) {
    const findings: Finding[] = analyzeSourceFile(sourceFile);
    results.push({ file: sourceFile.getFilePath(), findings });
  }

  return results;
}

function resolvePattern(pattern: string, cwd?: string): string {
  if (!cwd) return pattern;
  if (pattern.startsWith("/")) return pattern;
  return `${cwd.replace(/\/$/, "")}/${pattern}`;
}
