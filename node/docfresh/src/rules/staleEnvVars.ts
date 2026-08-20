import { extractCodeSegments } from "../internal/codeSegments.js";
import type { CheckStaleEnvVarsOptions, Violation } from "../types.js";

/**
 * Matches SCREAMING_SNAKE_CASE tokens, e.g. `DATABASE_URL`, `API_KEY`.
 * Requiring at least one underscore is a false-positive guard: it avoids
 * flagging plain acronyms like `URL`, `ID`, or `JSON` that appear in code
 * but aren't env var references.
 */
const ENV_VAR_RE = /\b[A-Z][A-Z0-9]*(?:_[A-Z0-9]+)+\b/g;

/**
 * Scans docs (README/markdown) content for SCREAMING_SNAKE_CASE
 * environment-variable-shaped references inside code fences or inline code
 * spans, and flags any that aren't in the caller-supplied list of env vars
 * actually used by the codebase.
 *
 * Unlike `checkStaleNpmScripts`, there's no single source of truth to
 * cross-reference automatically (env vars aren't declared in
 * package.json), so the caller must supply the valid set — e.g. by
 * grepping `process.env.*` references, or from a `.env.example` file.
 */
export function checkStaleEnvVars(
  docsContent: string,
  options: CheckStaleEnvVarsOptions,
): Violation[] {
  const validEnvVars = new Set(options.validEnvVars);
  const segments = extractCodeSegments(docsContent);
  const seen = new Set<string>();
  const violations: Violation[] = [];

  for (const segment of segments) {
    ENV_VAR_RE.lastIndex = 0;
    let match: RegExpExecArray | null;
    while ((match = ENV_VAR_RE.exec(segment.text)) !== null) {
      const name = match[0];
      if (validEnvVars.has(name)) continue;
      if (seen.has(name)) continue;
      seen.add(name);
      violations.push({
        rule: "stale-env-var",
        reference: name,
        line: segment.line,
        message: `Docs reference env var \`${name}\`, but it's not in the known set of valid env vars.`,
      });
    }
  }

  return violations;
}
