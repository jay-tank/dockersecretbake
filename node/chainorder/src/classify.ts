import { CallExpression } from "ts-morph";
import { MiddlewareCategory } from "./types.js";

const HTTP_METHODS = new Set(["get", "post", "put", "delete", "patch"]);

/** Name patterns recognized as an authentication-shaped middleware call. */
const AUTH_NAME_PATTERNS = [
  /^authenticate(\(.*\))?$/i,
  /^requireauth\w*(\(.*\))?$/i,
  /^isauthenticated(\(.*\))?$/i,
  /^ensureloggedin(\(.*\))?$/i,
  /^ensureauthenticated(\(.*\))?$/i,
  /passport\.authenticate\s*\(/i,
];

/**
 * Determines whether a call expression is `x.use(...)`, `x.get(...)`, etc.
 * for a variable shaped like an Express app/router (`app`, `router`, or any
 * identifier assigned from `express()` / `express.Router()` — we don't do
 * full type-checking in v0.1, we accept the common identifier names plus
 * any variable created via `express.Router()`).
 */
export function getMemberCall(
  call: CallExpression,
): { object: string; method: string } | null {
  const expr = call.getExpression();
  const text = expr.getText();
  const match = text.match(/^([A-Za-z_$][\w$]*)\.(use|get|post|put|delete|patch)$/);
  if (!match) return null;
  return { object: match[1], method: match[2] };
}

export function isHttpMethod(method: string): boolean {
  return HTTP_METHODS.has(method);
}

/**
 * Classifies the argument text passed to `.use(...)` into a security
 * middleware category, or "other" if it doesn't match a recognized pattern.
 */
export function classifyMiddlewareArgs(argsText: string[]): MiddlewareCategory {
  const joined = argsText.join(", ");

  if (/\bhelmet\s*\(/.test(joined) || /\bhelmet\b(?!\s*\()/.test(joined)) {
    return "helmet";
  }
  if (/\bcors\s*\(/.test(joined) || /^cors$/.test(joined.trim())) {
    return "cors";
  }
  if (/\brate[-_]?limit\b/i.test(joined) || /\brateLimit\s*\(/.test(joined)) {
    return "rate-limit";
  }
  for (const pattern of AUTH_NAME_PATTERNS) {
    if (pattern.test(joined)) return "auth";
  }
  // Bare identifier names that strongly suggest auth without being one of
  // the exact patterns above (e.g. `authMiddleware`, `requireAuthentication`).
  if (/\bauth(entication|orize|orization)?middleware\b/i.test(joined)) {
    return "auth";
  }

  return "other";
}
