import { existsSync, statSync } from "node:fs";
import { collectRoutesFromDirectory } from "./detect.js";
import { matchesAnyGlob } from "./match.js";
import { operationKey } from "./normalize.js";
import { loadSpecOperations, SpecParseError } from "./parseSpec.js";
import { AnalyzeOptions, AnalyzeResult, Finding } from "./types.js";

export class UsageError extends Error {}

/**
 * Cross-references spec operations against source-code route registrations
 * and produces AS001 (spec has it, code doesn't) and AS002 (code has it,
 * spec doesn't) findings.
 */
export function analyze(options: AnalyzeOptions): AnalyzeResult {
  if (!existsSync(options.specPath)) {
    throw new UsageError(`Spec file not found: ${options.specPath}`);
  }

  let specOperations;
  try {
    specOperations = loadSpecOperations(options.specPath);
  } catch (err) {
    if (err instanceof SpecParseError) {
      throw new UsageError(err.message);
    }
    throw err;
  }

  if (!existsSync(options.sourceDir) || !statSync(options.sourceDir).isDirectory()) {
    throw new UsageError(`Source directory not found: ${options.sourceDir}`);
  }

  const { routes, filesScanned } = collectRoutesFromDirectory(options.sourceDir);
  if (filesScanned === 0) {
    throw new UsageError(`No .ts/.js source files found under: ${options.sourceDir}`);
  }

  const routeKeys = new Set(routes.map((r) => operationKey(r.method, r.normalizedPath)));
  const specKeys = new Set(specOperations.map((o) => operationKey(o.method, o.normalizedPath)));

  const findings: Finding[] = [];
  const ignorePaths = options.ignorePaths ?? [];

  // AS001: spec operation with no matching route found anywhere in source.
  for (const op of specOperations) {
    const key = operationKey(op.method, op.normalizedPath);
    if (routeKeys.has(key)) continue;
    findings.push({
      rule: "AS001",
      severity: "blocker",
      method: op.method,
      path: op.normalizedPath,
      message:
        `${op.method.toUpperCase()} ${op.normalizedPath} is documented in the OpenAPI spec ` +
        `(as "${op.rawPath}") but no matching Express route was found anywhere in ${options.sourceDir}. ` +
        `This is either a phantom/removed endpoint or broken documentation.`,
    });
  }

  // AS002: route registered in source with no matching spec entry.
  for (const route of routes) {
    const key = operationKey(route.method, route.normalizedPath);
    if (specKeys.has(key)) continue;
    if (matchesAnyGlob(route.normalizedPath, ignorePaths)) continue;

    findings.push({
      rule: "AS002",
      severity: "warning",
      method: route.method,
      path: route.normalizedPath,
      message:
        `${route.method.toUpperCase()} ${route.normalizedPath} is registered at ` +
        `${route.file}:${route.line}:${route.column} but has no matching entry in the OpenAPI spec. ` +
        `This is undocumented API surface.`,
      route,
    });
  }

  return { findings, specOperations, routeRegistrations: routes, filesScanned };
}
