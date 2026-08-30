import { existsSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";
import { walkNodeModules } from "./walker.js";
import type { Finding, InstallScriptEntry, Relationship, ScanOptions, ScanResult, ScriptType } from "./types.js";

const SCRIPT_TYPES: ScriptType[] = ["preinstall", "install", "postinstall"];

export class UsageError extends Error {}

interface RootPackageJson {
  dependencies?: Record<string, string>;
  devDependencies?: Record<string, string>;
  optionalDependencies?: Record<string, string>;
  peerDependencies?: Record<string, string>;
}

function loadRootDirectDependencyNames(projectDir: string): Set<string> {
  const pkgJsonPath = join(projectDir, "package.json");
  if (!existsSync(pkgJsonPath)) {
    throw new UsageError(`no package.json found in ${projectDir}`);
  }
  let raw: string;
  try {
    raw = readFileSync(pkgJsonPath, "utf8");
  } catch (err) {
    throw new UsageError(`could not read ${pkgJsonPath}: ${err instanceof Error ? err.message : String(err)}`);
  }
  let parsed: RootPackageJson;
  try {
    parsed = JSON.parse(raw) as RootPackageJson;
  } catch (err) {
    throw new UsageError(`could not parse ${pkgJsonPath} as JSON: ${err instanceof Error ? err.message : String(err)}`);
  }

  return new Set([
    ...Object.keys(parsed.dependencies ?? {}),
    ...Object.keys(parsed.devDependencies ?? {}),
    ...Object.keys(parsed.optionalDependencies ?? {}),
    ...Object.keys(parsed.peerDependencies ?? {}),
  ]);
}

/**
 * Scans a project's installed node_modules tree for packages that declare
 * preinstall/install/postinstall lifecycle scripts.
 *
 * Data source: this reads the actual installed `node_modules/*\/package.json`
 * files on disk — NOT the lockfile. A `package-lock.json` (v2/v3) records the
 * resolved dependency graph and integrity hashes, but does not reliably carry
 * each package's own `scripts` block for every npm/lockfile version, and even
 * when a `hasInstallScript` flag is present it is a boolean, not the literal
 * command. Reading `node_modules/*\/package.json` directly is the ground
 * truth of what `npm install` will actually execute on this machine, at the
 * cost of requiring a real `npm install` (or equivalent) to have already
 * happened. See DETAILS.md for the full rationale.
 */
export function scan(options: ScanOptions): ScanResult {
  const { projectDir } = options;
  const denyList = new Set(options.denyList ?? []);

  if (!existsSync(projectDir) || !statSync(projectDir).isDirectory()) {
    throw new UsageError(`project directory not found: ${projectDir}`);
  }

  const directDeps = loadRootDirectDependencyNames(projectDir);

  const nodeModulesDir = join(projectDir, "node_modules");
  if (!existsSync(nodeModulesDir) || !statSync(nodeModulesDir).isDirectory()) {
    throw new UsageError(
      `no node_modules/ found in ${projectDir} — run \`npm install\` first (npminstallscriptgap reads the installed tree, not just the lockfile)`
    );
  }

  const installedPackages = walkNodeModules(projectDir, nodeModulesDir);

  const entries: InstallScriptEntry[] = [];
  for (const pkg of installedPackages) {
    for (const scriptType of SCRIPT_TYPES) {
      const command = pkg.scripts[scriptType];
      if (!command) continue;

      const relationship: Relationship = directDeps.has(pkg.name) ? "direct" : "transitive";
      entries.push({
        name: pkg.name,
        version: pkg.version,
        path: pkg.relPath,
        scriptType,
        command,
        relationship,
      });
    }
  }

  const findings: Finding[] = [];
  for (const entry of entries) {
    if (denyList.has(entry.name)) {
      findings.push({
        rule: "DENYLISTED",
        severity: "error",
        entry,
        message: `${entry.name}@${entry.version} is on the deny list and declares a ${entry.scriptType} script`,
      });
      continue;
    }

    if (entry.relationship === "transitive") {
      findings.push({
        rule: "IS001",
        severity: "warning",
        entry,
        message: `transitive dependency ${entry.name}@${entry.version} declares a ${entry.scriptType} script`,
      });
    } else {
      findings.push({
        rule: "IS002",
        severity: "warning",
        entry,
        message: `direct dependency ${entry.name}@${entry.version} declares a ${entry.scriptType} script`,
      });
    }
  }

  const directCount = entries.filter((e) => e.relationship === "direct").length;
  const transitiveCount = entries.filter((e) => e.relationship === "transitive").length;

  return {
    projectDir,
    packagesScanned: installedPackages.length,
    entries,
    findings,
    directCount,
    transitiveCount,
  };
}
