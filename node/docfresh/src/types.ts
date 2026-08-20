/**
 * A single stale-reference finding.
 */
export interface Violation {
  /** Which rule produced this finding. */
  rule: "stale-npm-script" | "stale-env-var";
  /** Human-readable explanation. */
  message: string;
  /** The exact reference text found in the docs (e.g. the script or env var name). */
  reference: string;
  /** 1-based line number in the docs file where the reference was found. */
  line: number;
}

/** Shape of the subset of package.json this package reads. */
export interface PackageJsonLike {
  scripts?: Record<string, string>;
}

/** Options for `checkStaleNpmScripts`. */
export interface CheckStaleNpmScriptsOptions {
  /** Script names to additionally treat as valid, on top of package.json's `scripts` keys. */
  extraValidScripts?: string[];
}

/** Options for `checkStaleEnvVars`. */
export interface CheckStaleEnvVarsOptions {
  /** The set of env var names that are actually valid/used in the codebase. */
  validEnvVars: string[];
}
