import { readFileSync, existsSync } from "node:fs";
import { join, dirname } from "node:path";
import { findModuleScopeSingletonPatterns } from "./singletonPatterns.js";
import type { AnalyzePackageOptions, AnalyzePackageResult, Finding } from "./types.js";

interface ExportsConditionMap {
  [condition: string]: string | ExportsConditionMap | null;
}

function resolveConditionFile(
  conditions: string | ExportsConditionMap | null,
  wanted: "require" | "import"
): string | null {
  if (conditions === null) return null;
  if (typeof conditions === "string") return conditions;
  if (wanted in conditions) {
    const v = conditions[wanted];
    return typeof v === "string" ? v : resolveConditionFile(v, wanted);
  }
  if ("default" in conditions) {
    const v = conditions.default;
    return typeof v === "string" ? v : resolveConditionFile(v, wanted);
  }
  return null;
}

function getDualEntryFiles(
  exportsField: unknown
): { requireFile: string | null; importFile: string | null } {
  if (!exportsField || typeof exportsField !== "object") {
    return { requireFile: null, importFile: null };
  }
  const exp = exportsField as Record<string, unknown>;
  // Common shape: exports["."] = { require: ..., import: ... }
  const root = "." in exp ? exp["."] : exp;
  if (!root || typeof root !== "object") return { requireFile: null, importFile: null };
  const rootMap = root as ExportsConditionMap;
  return {
    requireFile: resolveConditionFile(rootMap, "require"),
    importFile: resolveConditionFile(rootMap, "import"),
  };
}

/**
 * Analyzes a single installed package directory for dual-package hazard risk:
 *
 * 1. split-entry-singleton-state: package.json `exports` serves different
 *    physical files for `require` and `import`, AND at least one of those
 *    files declares module-scope singleton/shared state — meaning a process
 *    that loads the package via both loaders gets two independent instances
 *    of state that's supposed to be shared (instanceof checks, caches,
 *    registries, etc. silently diverge).
 */
export function analyzePackage(options: AnalyzePackageOptions): AnalyzePackageResult {
  const { packageDir } = options;
  const pkgJsonPath = join(packageDir, "package.json");
  if (!existsSync(pkgJsonPath)) {
    return { packageName: null, findings: [] };
  }

  const pkgJson = JSON.parse(readFileSync(pkgJsonPath, "utf8"));
  const packageName: string | null = pkgJson.name ?? null;
  const findings: Finding[] = [];

  const { requireFile, importFile } = getDualEntryFiles(pkgJson.exports);

  if (requireFile && importFile && requireFile !== importFile) {
    const requirePath = join(packageDir, requireFile);
    const importPath = join(packageDir, importFile);

    const requireMatches = existsSync(requirePath)
      ? findModuleScopeSingletonPatterns(readFileSync(requirePath, "utf8"))
      : [];
    const importMatches = existsSync(importPath)
      ? findModuleScopeSingletonPatterns(readFileSync(importPath, "utf8"))
      : [];

    if (requireMatches.length > 0 || importMatches.length > 0) {
      findings.push({
        kind: "split-entry-singleton-state",
        packageName: packageName ?? packageDir,
        severity: "error",
        message:
          `"${packageName ?? packageDir}" serves separate files for require() ` +
          `(${requireFile}) and import (${importFile}), and at least one of them ` +
          `declares module-scope singleton/shared state. If both files load in the ` +
          `same process (dual-package hazard), that state will silently duplicate — ` +
          `breaking instanceof checks, caches, or registries that assume a single instance.`,
        detail: {
          requireFile,
          importFile,
          requireMatches,
          importMatches,
        },
      });
    }
  }

  return { packageName, findings };
}
