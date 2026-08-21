/**
 * Extracts the text of every fenced code block (``` ... ```) and inline code
 * span (`...`) in a markdown document. Nested/escaped backticks are not
 * handled specially — this is a plain-text heuristic, not a markdown parser
 * (documented limitation in DETAILS.md).
 */
function extractCodeRegions(markdown: string): string {
  const fenced = markdown.match(/```[\s\S]*?```/g) ?? [];
  const inline = markdown.match(/`[^`\n]+`/g) ?? [];
  return [...fenced, ...inline].join("\n");
}

function escapeRegExp(s: string): string {
  return s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

/**
 * True if `name` appears in `text` bounded on both sides (or at the string
 * edges) by a non-alphanumeric, non-underscore, non-`$` character. This is
 * the "prose" match rule: it prevents an identifier like `Set` from
 * matching inside an unrelated word like "Setting", while still matching
 * plain-English mentions of the exact symbol name.
 */
function hasBoundaryMatch(name: string, text: string): boolean {
  const pattern = new RegExp(`(^|[^A-Za-z0-9_$])${escapeRegExp(name)}([^A-Za-z0-9_$]|$)`);
  return pattern.test(text);
}

/**
 * Decides whether an exported symbol name is "documented" in the given
 * markdown text, per the rule chosen for v0.1:
 *
 *   documented = (name appears as a plain substring anywhere inside a
 *                 fenced code block or inline code span)
 *                OR
 *                (name appears anywhere in the full text with a
 *                 non-alphanumeric/non-`_`/non-`$` boundary on both sides)
 *
 * This is deliberately a purely textual/substring rule, not semantic or
 * NLP-based matching. It has two documented failure modes:
 *
 *   - False negatives: a symbol described only in prose without ever
 *     naming it literally (e.g. "the main parsing function" instead of
 *     "`parse`") will be flagged as undocumented even though a human
 *     reader would consider it covered.
 *   - False positives: a symbol name that happens to be a common English
 *     word (e.g. an export literally named `config` or `Result`) can match
 *     a coincidental, unrelated use of that word in prose. The boundary
 *     requirement narrows this but does not eliminate it; the code-span
 *     match path is intentionally the stronger, lower-false-positive
 *     signal (an identifier written in backticks or a code fence is much
 *     more likely to genuinely refer to the symbol).
 */
export function isDocumented(name: string, markdownText: string): boolean {
  const codeRegions = extractCodeRegions(markdownText);
  if (codeRegions.includes(name)) return true;
  return hasBoundaryMatch(name, markdownText);
}
