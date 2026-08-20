export type FindingKind =
  | "split-entry-singleton-state"
  | "duplicate-install"
  | "self-referencing-exports";

export interface Finding {
  kind: FindingKind;
  packageName: string;
  message: string;
  detail: Record<string, unknown>;
  severity: "warning" | "error";
}

export interface AnalyzePackageOptions {
  /** Absolute path to the package directory (containing package.json). */
  packageDir: string;
}

export interface AnalyzePackageResult {
  packageName: string | null;
  findings: Finding[];
}

export interface ScanNodeModulesOptions {
  /** Absolute path to a project root (containing node_modules). */
  rootDir: string;
  /** Optional: limit the scan to these package names. */
  only?: string[];
}

export interface ScanNodeModulesResult {
  findings: Finding[];
  packagesScanned: number;
}
