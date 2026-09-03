import { Project } from "ts-morph";
import { analyzeSourceFile, collectEvents } from "./detect.js";
import { AnalyzeResult, Finding } from "./types.js";

export { analyzeSourceFile, collectEvents } from "./detect.js";
export type {
  AnalyzeResult,
  Finding,
  FindingRule,
  FindingSeverity,
  MiddlewareCategory,
} from "./types.js";

export interface AnalyzeFilesOptions {
  /** Glob patterns (relative to cwd, or absolute) of files to analyze. */
  patterns: string[];
  cwd?: string;
}

/**
 * Analyzes a set of .js/.ts Express app files for the middleware-registration-
 * order gap (MO001 blocker, MO002 warning), each file analyzed independently
 * in its own source order (see DETAILS.md for the single-file scope).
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
    const { expressAppFound } = collectEvents(sourceFile);
    results.push({ file: sourceFile.getFilePath(), expressAppFound, findings });
  }

  return results;
}

function resolvePattern(pattern: string, cwd?: string): string {
  if (!cwd) return pattern;
  if (pattern.startsWith("/")) return pattern;
  return `${cwd.replace(/\/$/, "")}/${pattern}`;
}
