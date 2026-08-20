import * as ts from "typescript";
import type { Shape, PropShape } from "./shape.js";

interface Resolved {
  shape: Shape;
  optional: boolean;
}

/**
 * Walks a Zod builder-call expression (e.g. `z.object({...})`,
 * `z.string().optional()`, `z.array(z.number())`) and produces a
 * normalized Shape. Returns undefined if the expression is not a
 * recognizable Zod builder chain at all (e.g. a plain identifier).
 */
export function extractZodShape(expr: ts.Expression): Shape | undefined {
  return resolve(expr)?.shape;
}

function resolve(expr: ts.Expression): Resolved | undefined {
  if (!ts.isCallExpression(expr)) return undefined;

  const callee = expr.expression;
  if (!ts.isPropertyAccessExpression(callee)) {
    return { shape: { kind: "unresolved", reason: "unsupported expression" }, optional: false };
  }

  const method = callee.name.text;

  // z.<method>(...) — base of the chain
  if (ts.isIdentifier(callee.expression) && (callee.expression.text === "z" || callee.expression.text === "zod")) {
    return { shape: buildFromNamespaceCall(method, expr), optional: false };
  }

  // Chained call on an inner Zod expression: <inner>.optional(), .array(), etc.
  const inner = resolve(callee.expression);
  const innerShape: Shape = inner?.shape ?? { kind: "unresolved", reason: "unresolved base" };

  switch (method) {
    case "optional":
    case "nullish":
      return { shape: innerShape, optional: true };
    case "default":
    case "catch":
    case "describe":
    case "readonly":
    case "brand":
      return { shape: innerShape, optional: inner?.optional ?? false };
    case "nullable":
      return {
        shape: { kind: "union", options: [innerShape, { kind: "primitive", name: "null" }] },
        optional: inner?.optional ?? false,
      };
    case "array":
      return { shape: { kind: "array", element: innerShape }, optional: false };
    default:
      return { shape: { kind: "unresolved", reason: `unsupported method .${method}()` }, optional: false };
  }
}

function buildFromNamespaceCall(method: string, expr: ts.CallExpression): Shape {
  switch (method) {
    case "string":
      return { kind: "primitive", name: "string" };
    case "number":
      return { kind: "primitive", name: "number" };
    case "boolean":
      return { kind: "primitive", name: "boolean" };
    case "date":
      return { kind: "primitive", name: "date" };
    case "bigint":
      return { kind: "primitive", name: "bigint" };
    case "any":
      return { kind: "primitive", name: "any" };
    case "unknown":
      return { kind: "primitive", name: "unknown" };
    case "literal": {
      const arg = expr.arguments[0];
      if (arg && (ts.isStringLiteral(arg) || ts.isNumericLiteral(arg))) {
        return { kind: "literal", value: arg.text };
      }
      return { kind: "unresolved", reason: "unsupported z.literal() argument" };
    }
    case "enum": {
      const arg = expr.arguments[0];
      if (arg && ts.isArrayLiteralExpression(arg)) {
        const values = arg.elements.filter(ts.isStringLiteral).map((el) => el.text);
        return { kind: "enum", values };
      }
      return { kind: "unresolved", reason: "unsupported z.enum() argument" };
    }
    case "array": {
      const arg = expr.arguments[0];
      const element = arg ? extractZodShape(arg) : undefined;
      return { kind: "array", element: element ?? { kind: "unresolved", reason: "unresolved array element" } };
    }
    case "union": {
      const arg = expr.arguments[0];
      if (arg && ts.isArrayLiteralExpression(arg)) {
        const options = arg.elements.map(
          (el) => extractZodShape(el) ?? ({ kind: "unresolved", reason: "unresolved union member" } as Shape)
        );
        return { kind: "union", options };
      }
      return { kind: "unresolved", reason: "unsupported z.union() argument" };
    }
    case "object": {
      const arg = expr.arguments[0];
      if (arg && ts.isObjectLiteralExpression(arg)) {
        const props: Record<string, PropShape> = {};
        for (const propNode of arg.properties) {
          if (!ts.isPropertyAssignment(propNode)) continue;
          const key = propNode.name.getText().replace(/^["']|["']$/g, "");
          const resolved = resolve(propNode.initializer) ?? {
            shape: { kind: "unresolved", reason: "unresolved property" } as Shape,
            optional: false,
          };
          props[key] = { type: resolved.shape, optional: resolved.optional };
        }
        return { kind: "object", props };
      }
      return { kind: "unresolved", reason: "unsupported z.object() argument" };
    }
    default:
      return { kind: "unresolved", reason: `unsupported z.${method}()` };
  }
}
