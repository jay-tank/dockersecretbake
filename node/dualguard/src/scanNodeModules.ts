import { readFileSync, existsSync, readdirSync, statSync } from "node:fs";
import { join } from "node:path";
import { analyzePackage } from "./analyzePackage.js";
import type { Finding, ScanNodeModulesOptions, ScanNodeModulesResult } from "./types.js";

/**
 * Walks a node_modules tree (including nested node_modules created by npm's
 * non-flat resolution for conflicting version ranges) and collects, for each
 * package name, every on-disk install location found.
 */
function findAllInstalls(nodeModulesDir: string, acc: Map<string, string[]>): void {
  if (!existsSync(nodeModulesDir)) return;
  let entries: string[];
  try {
    entries = readdirSync(nodeModulesDir);
  } catch {
    return;
  }

  for (const entry of entries) {
    if (entry === ".bin" || entry === ".package-lock.json") continue;
    const entryPath = join(nodeModulesDir, entry);
    let st;
    try {
      st = statSync(entryPath);
    } catch {
      continue;
    }
    if (!st.isDirectory()) continue;

    if (entry.startsWith("@")) {
      // Scoped packages: descend one more level.
      let scoped: string[];
      try {
        scoped = readdirSync(entryPath);
      } catch {
        continue;
      }
      for (const s of scoped) {
        const scopedPath = join(entryPath, s);
        const pkgJson = join(scopedPath, "package.json");
        if (existsSync(pkgJson)) {
          const name = `${entry}/${s}`;
          const list = acc.get(name) ?? [];
          list.push(scopedPath);
          acc.set(name, list);
        }
        findAllInstalls(join(scopedPath, "node_modules"), acc);
      }
      continue;
    }

    const pkgJson = join(entryPath, "package.json");
    if (existsSync(pkgJson)) {
      const list = acc.get(entry) ?? [];
      list.push(entryPath);
      acc.set(entry, list);
    }
    findAllInstalls(join(entryPath, "node_modules"), acc);
  }
}

/**
 * Scans a project's node_modules for the *realized* form of the dual-package
 * hazard: a single package name resolved to more than one on-disk install
 * (hoisted + nested copies from conflicting semver ranges) where that
 * package's package.json exposes different require/import entry files. In
 * that layout, a `require()` from one dependency and a dynamic `import()`
 * from another can each resolve to a *different* physical copy of the
 * "same" package — the textbook dual-package-hazard trigger — independent
 * of whether either copy has singleton state (that's the sharper check in
 * `analyzePackage`; this one flags exposure even without proving state).
 */
export function scanNodeModules(options: ScanNodeModulesOptions): ScanNodeModulesResult {
  const nodeModulesDir = join(options.rootDir, "node_modules");
  const installs = new Map<string, string[]>();
  findAllInstalls(nodeModulesDir, installs);

  const findings: Finding[] = [];
  let packagesScanned = 0;

  for (const [name, paths] of installs) {
    if (options.only && !options.only.includes(name)) continue;
    packagesScanned++;
    const uniquePaths = Array.from(new Set(paths));
    if (uniquePaths.length < 2) continue;

    // Confirm at least one install actually declares dual require/import
    // entries pointing at different files — otherwise duplicate installs are
    // harmless for this hazard (each loader gets a consistent single file).
    let hasDualEntry = false;
    let versions: string[] = [];
    for (const p of uniquePaths) {
      try {
        const pkgJson = JSON.parse(readFileSync(join(p, "package.json"), "utf8"));
        versions.push(pkgJson.version ?? "unknown");
        const result = analyzePackage({ packageDir: p });
        // Re-derive dual-entry presence independent of singleton findings.
        const exp = pkgJson.exports;
        if (exp && typeof exp === "object") {
          const root = "." in exp ? exp["."] : exp;
          if (root && typeof root === "object" && "require" in root && "import" in root) {
            hasDualEntry = true;
          }
        }
        findings.push(...result.findings);
      } catch {
        // ignore unreadable package.json
      }
    }

    if (hasDualEntry) {
      findings.push({
        kind: "duplicate-install",
        packageName: name,
        severity: "warning",
        message:
          `"${name}" is installed at ${uniquePaths.length} different on-disk locations ` +
          `(versions: ${Array.from(new Set(versions)).join(", ")}) and declares separate ` +
          `require/import entry files. If different parts of the dependency graph reach ` +
          `this package via require() vs import(), they may load different physical ` +
          `copies — the realized dual-package hazard.`,
        detail: { paths: uniquePaths, versions },
      });
    }
  }

  return { findings, packagesScanned };
}
