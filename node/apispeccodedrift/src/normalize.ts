/**
 * Normalizes a path template from either OpenAPI (`{id}`) or Express
 * (`:id`) styles into one canonical shape so the two sources can be compared.
 *
 * Rules (documented in DETAILS.md):
 * - OpenAPI `{param}` segments become `:param`.
 * - Express `:param` segments are left as-is (already the canonical shape).
 * - A trailing slash is stripped (except for the root path `/`).
 * - The path is otherwise compared case-sensitively and literally — no
 *   attempt is made to resolve regex routes, wildcard `*` segments, or
 *   optional-parameter syntax (`:id?`); see DETAILS.md "Out of scope".
 */
export function normalizePath(rawPath: string): string {
  let path = rawPath.trim();

  if (!path.startsWith("/")) {
    path = `/${path}`;
  }

  // OpenAPI style: {param} -> :param
  path = path.replace(/\{([^}]+)\}/g, ":$1");

  // Strip trailing slash, except for the root path itself.
  if (path.length > 1 && path.endsWith("/")) {
    path = path.slice(0, -1);
  }

  return path;
}

/** Builds the "METHOD path" key used to match spec operations against routes. */
export function operationKey(method: string, normalizedPath: string): string {
  return `${method.toLowerCase()} ${normalizedPath}`;
}
