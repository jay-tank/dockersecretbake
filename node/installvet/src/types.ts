export type ScriptType = "preinstall" | "install" | "postinstall";

export type Relationship = "direct" | "transitive";

export interface InstallScriptEntry {
  /** Package name, including scope (e.g. "@org/pkg"). */
  name: string;
  /** Version declared in the package's own package.json. */
  version: string;
  /** Filesystem path to the package directory, relative to the project root. */
  path: string;
  /** Which of the three lifecycle scripts this entry represents. */
  scriptType: ScriptType;
  /** The literal command string from the package's own package.json scripts block. */
  command: string;
  /** Whether the root project depends on this package directly or only transitively. */
  relationship: Relationship;
}

export type FindingRule = "IS001" | "IS002" | "DENYLISTED";

export interface Finding {
  rule: FindingRule;
  severity: "warning" | "error";
  entry: InstallScriptEntry;
  message: string;
}

export interface ScanOptions {
  /** Root of the project to scan; must contain node_modules and package.json. */
  projectDir: string;
  /** Package names that always produce a hard failure when found with an install script. */
  denyList?: string[];
}

export interface ScanResult {
  projectDir: string;
  /** Total number of installed packages inspected (each package.json read once). */
  packagesScanned: number;
  entries: InstallScriptEntry[];
  findings: Finding[];
  directCount: number;
  transitiveCount: number;
}
