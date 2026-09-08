import { Node, ParameterDeclaration, SyntaxKind } from "ts-morph";

/** Describes why an expression is considered an "untrusted JSON source". */
export interface UntrustedSource {
  kind: "fetch-json" | "json-parse" | "express-body";
  /** Human-readable description of the specific call/access matched. */
  detail: string;
}

const AXIOS_METHOD_PATTERN = /\baxios(?:\.\w+)?\.(get|post|put|delete|patch|request)\s*\(/;
const FETCH_CALL_PATTERN = /(^|[^.\w])fetch\s*\(/;
const REQ_PARAM_NAME_PATTERN = /^req(uest)?$/i;
const REQ_TYPE_PATTERN = /\bRequest\b/;
const EXPRESS_BODY_PROPS = new Set(["body", "query", "params"]);

/**
 * Returns whether `expr` (already unwrapped of parens/await) is itself a
 * direct untrusted-JSON-source expression: `<fetchOrAxiosResult>.json()`,
 * `JSON.parse(...)`, or `req.body`/`req.query`/`req.params` inside a
 * function whose first parameter looks like an Express request.
 */
export function classifyDirectSource(expr: Node): UntrustedSource | null {
  // `JSON.parse(...)`
  if (Node.isCallExpression(expr)) {
    const calleeText = expr.getExpression().getText();
    if (calleeText === "JSON.parse") {
      return { kind: "json-parse", detail: "JSON.parse(...)" };
    }

    // `<something>.json()` where the receiver chain looks like fetch/axios.
    const callee = expr.getExpression();
    if (Node.isPropertyAccessExpression(callee) && callee.getName() === "json") {
      const receiverText = unwrapText(callee.getExpression());
      if (FETCH_CALL_PATTERN.test(receiverText) || AXIOS_METHOD_PATTERN.test(receiverText)) {
        return { kind: "fetch-json", detail: `${receiverText}.json()` };
      }
      // Receiver is a bare identifier: caller resolves whether that
      // identifier was itself assigned from fetch/axios (see resolveIdentifierSource).
      if (Node.isIdentifier(callee.getExpression())) {
        return { kind: "fetch-json", detail: `${receiverText}.json()` };
      }
    }
  }

  // `req.body` / `req.query` / `req.params`
  if (Node.isPropertyAccessExpression(expr)) {
    const name = expr.getName();
    if (EXPRESS_BODY_PROPS.has(name) && Node.isIdentifier(expr.getExpression())) {
      const objName = expr.getExpression().getText();
      if (looksLikeExpressRequestParam(expr, objName)) {
        return { kind: "express-body", detail: `${objName}.${name}` };
      }
    }
  }

  return null;
}

/**
 * Given a bare identifier used as the receiver of `.json()`, checks whether
 * it was declared (in the enclosing scope) directly from a `fetch(...)` or
 * `axios.<method>(...)` call, e.g. `const res = await fetch(url);`.
 * This is a function-body-local, text-based heuristic (see DETAILS.md) —
 * it does not follow the identifier across function boundaries.
 */
export function resolveIdentifierFetchSource(identifierName: string, scopeText: string): boolean {
  const pattern = new RegExp(
    `\\b(?:const|let|var)\\s+${escapeRegExp(identifierName)}\\s*=\\s*(?:await\\s+)?` +
      `(?:fetch\\s*\\(|axios(?:\\.\\w+)?\\.(?:get|post|put|delete|patch|request)\\s*\\()`,
  );
  return pattern.test(scopeText);
}

function looksLikeExpressRequestParam(node: Node, paramName: string): boolean {
  const fn = node.getFirstAncestor(
    (a) =>
      Node.isFunctionDeclaration(a) ||
      Node.isFunctionExpression(a) ||
      Node.isArrowFunction(a) ||
      Node.isMethodDeclaration(a),
  );
  if (!fn) return false;
  const params = (fn as unknown as { getParameters(): ParameterDeclaration[] }).getParameters();
  const match = params.find((p) => p.getName() === paramName);
  if (!match) return false;

  if (REQ_PARAM_NAME_PATTERN.test(paramName)) return true;

  const typeNode = match.getTypeNode();
  if (typeNode && REQ_TYPE_PATTERN.test(typeNode.getText())) return true;

  return false;
}

function unwrapText(node: Node): string {
  let current: Node = node;
  while (
    Node.isParenthesizedExpression(current) ||
    current.getKind() === SyntaxKind.AwaitExpression
  ) {
    current = current.isKind(SyntaxKind.AwaitExpression)
      ? current.asKindOrThrow(SyntaxKind.AwaitExpression).getExpression()
      : current.asKindOrThrow(SyntaxKind.ParenthesizedExpression).getExpression();
  }
  return current.getText();
}

export function unwrapExpression(node: Node): Node {
  let current: Node = node;
  while (
    Node.isParenthesizedExpression(current) ||
    current.getKind() === SyntaxKind.AwaitExpression
  ) {
    current = current.isKind(SyntaxKind.AwaitExpression)
      ? current.asKindOrThrow(SyntaxKind.AwaitExpression).getExpression()
      : current.asKindOrThrow(SyntaxKind.ParenthesizedExpression).getExpression();
  }
  return current;
}

function escapeRegExp(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}
