/**
 * Minimal glob matcher for `--ignore-path` patterns, supporting `*` (matches
 * any run of characters, including none, but not required to respect path
 * separators specially — kept intentionally simple for v0.1) and `?`
 * (matches exactly one character). No brace expansion, no `**` special
 * casing beyond what `*` already provides, no character classes.
 */
export function globToRegExp(glob: string): RegExp {
  let pattern = "";
  for (const ch of glob) {
    if (ch === "*") {
      pattern += ".*";
    } else if (ch === "?") {
      pattern += ".";
    } else {
      pattern += ch.replace(/[.+^${}()|[\]\\]/g, "\\$&");
    }
  }
  return new RegExp(`^${pattern}$`);
}

export function matchesAnyGlob(value: string, globs: string[]): boolean {
  return globs.some((glob) => globToRegExp(glob).test(value));
}
