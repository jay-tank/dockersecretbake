import { extractCodeSegments } from "../internal/codeSegments.js";
import type {
  CheckStaleNpmScriptsOptions,
  PackageJsonLike,
  Violation,
} from "../types.js";

/**
 * Matches `npm run <name>` / `npm run-script <name>` references. The
 * captured name must start with an alphanumeric character, which naturally
 * excludes placeholders like `npm run <script-name>` or `npm run $SCRIPT`.
 */
const NPM_RUN_RE = /\bnpm run(?:-script)?\s+([A-Za-z0-9][\w:.-]*)/g;

/**
 * Scans docs (README/markdown) content for `npm run <script>` references
 * inside code fences or inline code spans, and flags any whose script name
 * is not a key in the project's `package.json` `scripts` block.
 *
 * This is the v0.1 core rule: deterministic and low-false-positive, since
 * it only looks at code-formatted text and only flags exact, unambiguous
 * script-name mismatches.
 */
export function checkStaleNpmScripts(
  docsContent: string,
  packageJson: PackageJsonLike,
  options: CheckStaleNpmScriptsOptions = {},
): Violation[] {
  const validScripts = new Set([
    ...Object.keys(packageJson.scripts ?? {}),
    ...(options.extraValidScripts ?? []),
  ]);

  const segments = extractCodeSegments(docsContent);
  const seen = new Set<string>();
  const violations: Violation[] = [];

  for (const segment of segments) {
    NPM_RUN_RE.lastIndex = 0;
    let match: RegExpExecArray | null;
    while ((match = NPM_RUN_RE.exec(segment.text)) !== null) {
      const scriptName = match[1];
      if (validScripts.has(scriptName)) continue;
      if (seen.has(scriptName)) continue;
      seen.add(scriptName);
      violations.push({
        rule: "stale-npm-script",
        reference: scriptName,
        line: segment.line,
        message: `Docs reference \`npm run ${scriptName}\`, but "${scriptName}" is not defined in package.json's "scripts".`,
      });
    }
  }

  return violations;
}
