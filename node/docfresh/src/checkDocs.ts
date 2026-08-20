import { checkStaleEnvVars } from "./rules/staleEnvVars.js";
import { checkStaleNpmScripts } from "./rules/staleNpmScripts.js";
import type {
  CheckStaleEnvVarsOptions,
  CheckStaleNpmScriptsOptions,
  PackageJsonLike,
  Violation,
} from "./types.js";

export interface CheckDocsOptions {
  /** Extra script names to treat as valid beyond package.json's `scripts`. */
  extraValidScripts?: CheckStaleNpmScriptsOptions["extraValidScripts"];
  /**
   * Env vars actually used by the codebase. When provided, the env-var
   * staleness rule runs in addition to the npm-script rule; when omitted,
   * only the npm-script rule runs.
   */
  validEnvVars?: CheckStaleEnvVarsOptions["validEnvVars"];
}

/**
 * Runs all applicable docfresh rules over a docs file's content and returns
 * every violation found. Always runs the npm-script staleness rule; runs
 * the env-var staleness rule too if `validEnvVars` is supplied.
 */
export function checkDocs(
  docsContent: string,
  packageJson: PackageJsonLike,
  options: CheckDocsOptions = {},
): Violation[] {
  const violations: Violation[] = [
    ...checkStaleNpmScripts(docsContent, packageJson, {
      extraValidScripts: options.extraValidScripts,
    }),
  ];

  if (options.validEnvVars) {
    violations.push(
      ...checkStaleEnvVars(docsContent, { validEnvVars: options.validEnvVars }),
    );
  }

  return violations.sort((a, b) => a.line - b.line);
}
