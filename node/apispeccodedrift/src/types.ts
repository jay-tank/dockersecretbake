export type HttpMethod = "get" | "post" | "put" | "delete" | "patch";

export type FindingRule = "AS001" | "AS002";
export type FindingSeverity = "blocker" | "warning";

/** One (method, path) pair extracted from the OpenAPI spec, before normalization. */
export interface SpecOperation {
  method: HttpMethod;
  /** Raw path as written in the spec, e.g. "/users/{id}". */
  rawPath: string;
  /** Path normalized to Express-style segments, e.g. "/users/:id". */
  normalizedPath: string;
}

/** One (method, path) route registration found in source code. */
export interface RouteRegistration {
  method: HttpMethod;
  /** Raw path literal as written in source, e.g. "/users/:id". */
  rawPath: string;
  /** Path normalized (identical shape to spec normalization). */
  normalizedPath: string;
  file: string;
  line: number;
  column: number;
}

export interface Finding {
  rule: FindingRule;
  severity: FindingSeverity;
  method: HttpMethod;
  /** Normalized path, used for display and matching. */
  path: string;
  message: string;
  /** For AS002 (route with no spec entry): where in source it was found. */
  route?: RouteRegistration;
}

export interface AnalyzeOptions {
  /** Absolute or relative path to the OpenAPI spec file (JSON or YAML). */
  specPath: string;
  /** Directory to scan recursively for .ts/.js source files. */
  sourceDir: string;
  /** Glob-style patterns (via minimatch-lite matching, see match.ts) of normalized
   * paths to exclude from AS002 (undocumented route) reporting. */
  ignorePaths?: string[];
}

export interface AnalyzeResult {
  findings: Finding[];
  specOperations: SpecOperation[];
  routeRegistrations: RouteRegistration[];
  filesScanned: number;
}
