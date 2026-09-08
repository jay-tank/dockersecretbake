import { Node, SourceFile, SyntaxKind } from "ts-morph";
import { classifyMiddlewareArgs, getMemberCall, isHttpMethod } from "./classify.js";
import {
  Finding,
  MiddlewareCategory,
  MiddlewareRegistration,
  RouteRegistration,
} from "./types.js";

interface Event {
  kind: "middleware" | "route";
  line: number;
  column: number;
  middleware?: MiddlewareRegistration;
  route?: RouteRegistration;
}

/**
 * Walks a source file top-to-bottom in source order and returns every
 * `.use(...)` middleware registration and every HTTP-method route
 * registration found on an Express-shaped `app`/`router` object.
 *
 * "Source order" here is statement position in the file — the same order
 * Express itself will register handlers in at require-time, for a single
 * file with no conditional branching around the calls.
 */
export function collectEvents(sourceFile: SourceFile): { events: Event[]; expressAppFound: boolean } {
  const calls = sourceFile.getDescendantsOfKind(SyntaxKind.CallExpression);
  const events: Event[] = [];
  let expressAppFound = false;

  // Sort by position to guarantee source order regardless of AST traversal order.
  const sorted = [...calls].sort((a, b) => a.getPos() - b.getPos());

  for (const call of sorted) {
    const member = getMemberCall(call);
    if (!member) continue;

    const { line, column } = sourceFile.getLineAndColumnAtPos(call.getStart());

    if (member.method === "use") {
      expressAppFound = true;
      const argsText = call.getArguments().map((a) => a.getText());
      const category = classifyMiddlewareArgs(argsText);
      events.push({
        kind: "middleware",
        line,
        column,
        middleware: { line, column, category, raw: argsText.join(", ") },
      });
    } else if (isHttpMethod(member.method)) {
      expressAppFound = true;
      const args = call.getArguments();
      const path = extractPathLiteral(args[0]);
      events.push({
        kind: "route",
        line,
        column,
        route: { line, column, method: member.method, path },
      });
    }
  }

  return { events, expressAppFound };
}

function extractPathLiteral(arg: Node | undefined): string | null {
  if (!arg) return null;
  if (Node.isStringLiteral(arg)) {
    return arg.getLiteralText();
  }
  return null;
}

const SECURITY_CATEGORIES: MiddlewareCategory[] = ["helmet", "cors", "auth"];

/**
 * Analyzes a single Express-shaped source file for MO001/MO002 findings by
 * walking middleware/route registrations in source order.
 */
export function analyzeSourceFile(sourceFile: SourceFile): Finding[] {
  const { events, expressAppFound } = collectEvents(sourceFile);
  const filePath = sourceFile.getFilePath();
  const findings: Finding[] = [];

  if (!expressAppFound) return findings;

  // First registration line, per category, across the whole file.
  const firstRegistration = new Map<MiddlewareCategory, number>();
  for (const event of events) {
    if (event.kind !== "middleware" || !event.middleware) continue;
    const cat = event.middleware.category;
    if (!firstRegistration.has(cat)) {
      firstRegistration.set(cat, event.middleware.line);
    }
  }

  // Categories that are registered at least once before this point, as we
  // walk forward.
  const registeredSoFar = new Set<MiddlewareCategory>();

  for (const event of events) {
    if (event.kind === "middleware" && event.middleware) {
      registeredSoFar.add(event.middleware.category);
      continue;
    }

    if (event.kind === "route" && event.route) {
      const route = event.route;

      // MO001: missing helmet/cors/auth (whichever comes first is reported;
      // report one finding per missing security category still pending).
      for (const cat of SECURITY_CATEGORIES) {
        if (registeredSoFar.has(cat)) continue;
        const laterLine = firstRegistration.get(cat) ?? null;
        findings.push({
          rule: "MO001",
          severity: "blocker",
          file: filePath,
          line: route.line,
          column: route.column,
          method: route.method,
          path: route.path,
          category: cat,
          laterRegistrationLine: laterLine,
          message: buildMessage(route.method, route.path, cat, laterLine),
        });
      }

      // MO002: missing rate-limit (warning, separate/lower-confidence code).
      if (!registeredSoFar.has("rate-limit")) {
        const laterLine = firstRegistration.get("rate-limit") ?? null;
        if (laterLine !== null) {
          findings.push({
            rule: "MO002",
            severity: "warning",
            file: filePath,
            line: route.line,
            column: route.column,
            method: route.method,
            path: route.path,
            category: "rate-limit",
            laterRegistrationLine: laterLine,
            message: buildMessage(route.method, route.path, "rate-limit", laterLine),
          });
        }
      }
    }
  }

  return findings;
}

function buildMessage(
  method: string,
  path: string | null,
  category: MiddlewareCategory,
  laterLine: number | null,
): string {
  const routeDesc = path ? `${method.toUpperCase()} ${path}` : `${method.toUpperCase()} route`;
  const categoryLabel = categoryLabelFor(category);

  if (laterLine === null) {
    return `${routeDesc} is registered before any ${categoryLabel} middleware is set up in this file.`;
  }

  return (
    `${routeDesc} is registered before ${categoryLabel} is applied ` +
    `(app.use(...) for it is on line ${laterLine}) — this route runs without it. ` +
    `Move that app.use(...) above this route registration.`
  );
}

function categoryLabelFor(category: MiddlewareCategory): string {
  switch (category) {
    case "helmet":
      return "helmet()";
    case "cors":
      return "cors()";
    case "auth":
      return "authentication middleware";
    case "rate-limit":
      return "the rate limiter";
    default:
      return category;
  }
}
