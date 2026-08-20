/**
 * Heuristic static scan for module-level mutable/identity state that would
 * silently diverge if a module is instantiated twice in the same process —
 * the classic Node.js "dual package hazard" symptom (instanceof failures,
 * lost cache entries, duplicate singletons, mismatched Symbol registries).
 *
 * This is intentionally a heuristic, not a full static analyzer: it looks
 * for well-known top-level patterns in the *module scope* (not inside
 * functions/classes) of a CommonJS or ESM entry file.
 */

export interface SingletonPatternMatch {
  pattern: string;
  line: number;
  snippet: string;
}

const MODULE_SCOPE_PATTERNS: Array<{ name: string; re: RegExp }> = [
  { name: "new Map() at module scope", re: /^\s*(export\s+)?(const|let|var)\s+\w+\s*=\s*new Map\(/ },
  { name: "new WeakMap() at module scope", re: /^\s*(export\s+)?(const|let|var)\s+\w+\s*=\s*new WeakMap\(/ },
  { name: "new Set() at module scope", re: /^\s*(export\s+)?(const|let|var)\s+\w+\s*=\s*new Set\(/ },
  { name: "bare Symbol() (not Symbol.for) at module scope", re: /^\s*(export\s+)?(const|let|var)\s+\w+\s*=\s*Symbol\((?!.*Symbol\.for)/ },
  { name: "module-level mutable counter/registry object literal", re: /^\s*(export\s+)?(let|var)\s+\w+\s*=\s*(\{|\[)/ },
  { name: "process-global cache assignment (globalThis.__*)", re: /globalThis\.__\w+\s*=/ },
];

function stripLeadingWhitespace(line: string): string {
  return line.replace(/^\s+/, "");
}

/**
 * Scans source text for top-level (column 0, ignoring indentation) singleton
 * / shared-state patterns. Lines nested inside function or class bodies are
 * excluded via a simple brace-depth tracker — this is not a real parser, so
 * pathological formatting can produce false negatives/positives, but it is
 * deterministic and dependency-free.
 */
export function findModuleScopeSingletonPatterns(source: string): SingletonPatternMatch[] {
  const lines = source.split(/\r?\n/);
  const matches: SingletonPatternMatch[] = [];
  let depth = 0;

  for (let i = 0; i < lines.length; i++) {
    const rawLine = lines[i];
    const line = rawLine;
    const trimmed = stripLeadingWhitespace(line);

    // Only consider lines at module scope (brace depth 0 before this line).
    if (depth === 0) {
      for (const { name, re } of MODULE_SCOPE_PATTERNS) {
        if (re.test(line) || re.test(trimmed)) {
          matches.push({ pattern: name, line: i + 1, snippet: line.trim().slice(0, 120) });
          break;
        }
      }
    }

    // Extremely naive brace tracking: good enough to skip over function/class
    // bodies for the common formatting styles this heuristic targets.
    for (const ch of line) {
      if (ch === "{") depth++;
      else if (ch === "}") depth = Math.max(0, depth - 1);
    }
  }

  return matches;
}
