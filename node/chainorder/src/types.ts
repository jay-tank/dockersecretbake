export type FindingRule = "MO001" | "MO002";
export type FindingSeverity = "blocker" | "warning";

export type MiddlewareCategory = "helmet" | "cors" | "auth" | "rate-limit" | "other";

export interface Finding {
  rule: FindingRule;
  severity: FindingSeverity;
  file: string;
  /** Line of the route registration that is missing protection. */
  line: number;
  column: number;
  /** HTTP method of the route (get/post/put/delete/patch), lowercase. */
  method: string;
  /** Route path, if it was a string literal. */
  path: string | null;
  /** Which category of security middleware this route is missing. */
  category: MiddlewareCategory;
  /** Line where that middleware category IS registered later in the file, if any. */
  laterRegistrationLine: number | null;
  message: string;
}

export interface AnalyzeResult {
  file: string;
  /** True if at least one app/router-shaped `.use`/route call was found. */
  expressAppFound: boolean;
  findings: Finding[];
}

export interface MiddlewareRegistration {
  line: number;
  column: number;
  category: MiddlewareCategory;
  /** Raw text of the argument expression(s) passed to .use(...). */
  raw: string;
}

export interface RouteRegistration {
  line: number;
  column: number;
  method: string;
  path: string | null;
}
