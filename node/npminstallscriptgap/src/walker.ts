import { readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative } from "node:path";

export interface InstalledPackage {
  /** Package name as declared in its own package.json (falls back to derived name). */
  name: string;
  version: string;
  /** Path to the package directory, relative to the project root. */
  relPath: string;
  scripts: Record<string, string>;
}

interface RawPackageJson {
  name?: string;
  version?: string;
  scripts?: Record<string, string>;
}

const SKIP_ENTRIES = new Set([".bin", ".package-lock.json", ".cache"]);

/**
 * Walks a node_modules directory, yielding one entry per installed package,
 * including scoped (@org/pkg) packages and packages nested inside another
 * package's own node_modules.
 *
 * Why we recurse into nested node_modules: when two dependencies need
 * different major versions of the same package, npm nests the second copy
 * inside the dependent's own node_modules rather than hoisting it to the
 * project root's node_modules. A preinstall/install/postinstall script in a
 * nested copy is just as executable by npm as one at the top level, so we
 * recurse to unlimited depth rather than imposing an arbitrary cutoff — real
 * npm trees rarely nest more than 2-3 levels deep, but correctness matters
 * more here than a hard limit.
 *
 * Directories that fail to parse as JSON, or lack a package.json entirely,
 * are skipped silently: a package npm could not have installed with scripts
 * cannot itself declare any.
 */
export function walkNodeModules(projectDir: string, nodeModulesDir: string): InstalledPackage[] {
  const results: InstalledPackage[] = [];
  walkDir(projectDir, nodeModulesDir, results);
  return results;
}

function walkDir(projectDir: string, dir: string, results: InstalledPackage[]): void {
  let entries: string[];
  try {
    entries = readdirSync(dir);
  } catch {
    return;
  }

  for (const entry of entries) {
    if (SKIP_ENTRIES.has(entry) || entry.startsWith(".")) continue;

    const entryPath = join(dir, entry);
    let isDir = false;
    try {
      isDir = statSync(entryPath).isDirectory();
    } catch {
      continue;
    }
    if (!isDir) continue;

    if (entry.startsWith("@")) {
      let scopedEntries: string[];
      try {
        scopedEntries = readdirSync(entryPath);
      } catch {
        continue;
      }
      for (const scopedEntry of scopedEntries) {
        const scopedPath = join(entryPath, scopedEntry);
        try {
          if (!statSync(scopedPath).isDirectory()) continue;
        } catch {
          continue;
        }
        processPackageDir(projectDir, scopedPath, results);
        recurseNested(projectDir, scopedPath, results);
      }
      continue;
    }

    processPackageDir(projectDir, entryPath, results);
    recurseNested(projectDir, entryPath, results);
  }
}

function recurseNested(projectDir: string, packageDir: string, results: InstalledPackage[]): void {
  const nested = join(packageDir, "node_modules");
  try {
    if (statSync(nested).isDirectory()) {
      walkDir(projectDir, nested, results);
    }
  } catch {
    // no nested node_modules
  }
}

function processPackageDir(projectDir: string, packageDir: string, results: InstalledPackage[]): void {
  const pkgJsonPath = join(packageDir, "package.json");
  let raw: string;
  try {
    raw = readFileSync(pkgJsonPath, "utf8");
  } catch {
    return;
  }

  let parsed: RawPackageJson;
  try {
    parsed = JSON.parse(raw) as RawPackageJson;
  } catch {
    return;
  }

  results.push({
    name: parsed.name ?? deriveNameFromPath(packageDir),
    version: parsed.version ?? "0.0.0",
    relPath: relative(projectDir, packageDir),
    scripts: parsed.scripts ?? {},
  });
}

function deriveNameFromPath(packageDir: string): string {
  const parts = packageDir.split(/[\\/]/);
  const last = parts[parts.length - 1] ?? "";
  const parent = parts[parts.length - 2] ?? "";
  return parent.startsWith("@") ? `${parent}/${last}` : last;
}
