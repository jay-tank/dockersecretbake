import { Node, SourceFile, SyntaxKind } from "ts-morph";
import {
  classifyDirectSource,
  resolveIdentifierFetchSource,
  unwrapExpression,
  UntrustedSource,
} from "./sources.js";
import { Finding } from "./types.js";

/** Type-assertion targets that don't claim a specific external shape. */
const IGNORED_CAST_TYPES = new Set(["const", "unknown", "any"]);

/** Validation-shaped call patterns, checked against the enclosing function's text. */
const VALIDATION_CALL_PATTERN =
  /(?<!JSON)\.(parse|safeParse)\s*\(|\.decode\s*\(|\bvalidateOrReject\s*\(|\bvalidate\s*\(|\bajv\.compile\s*\(|\b(is|validate|assert)[A-Z]\w*\s*\(/;

interface CastSite {
  node: Node;
  castedType: string;
  source: UntrustedSource;
  /** Name of the variable holding the untrusted value, or null for an inline cast. */
  variableName: string | null;
}

export function analyzeSourceFile(sourceFile: SourceFile): Finding[] {
  const findings: Finding[] = [];
  const filePath = sourceFile.getFilePath();

  const castNodes = [
    ...sourceFile.getDescendantsOfKind(SyntaxKind.AsExpression),
    ...sourceFile.getDescendantsOfKind(SyntaxKind.TypeAssertionExpression),
  ];

  for (const castNode of castNodes) {
    const typeNode = Node.isAsExpression(castNode)
      ? castNode.getTypeNode()
      : castNode.getTypeNode();
    const castedType = typeNode?.getText() ?? "";
    if (IGNORED_CAST_TYPES.has(castedType)) continue;

    const innerExpr = unwrapExpression(castNode.getExpression());
    const site = resolveCastSite(castNode, innerExpr, castedType);
    if (!site) continue;

    const scope = getEnclosingScopeText(castNode);
    const finding = evaluateCastSite(site, scope, sourceFile, filePath);
    if (finding) findings.push(finding);
  }

  return findings;
}

function resolveCastSite(castNode: Node, innerExpr: Node, castedType: string): CastSite | null {
  const direct = classifyDirectSource(innerExpr);
  if (direct) {
    if (direct.kind === "fetch-json" && Node.isIdentifier(innerExpr)) {
      // handled below via identifier resolution too, but a direct match
      // (e.g. chained `(await fetch(...)).json()`) always counts.
    }
    return { node: castNode, castedType, source: direct, variableName: null };
  }

  if (Node.isIdentifier(innerExpr)) {
    const varName = innerExpr.getText();
    const scopeText = getEnclosingScopeText(castNode);
    const decl = findDeclarationInitializer(castNode, varName);
    if (decl) {
      const declSource = classifyDirectSource(unwrapExpression(decl));
      if (declSource) {
        return { node: castNode, castedType, source: declSource, variableName: varName };
      }
    }
    if (resolveIdentifierFetchSource(varName, scopeText)) {
      return {
        node: castNode,
        castedType,
        source: { kind: "fetch-json", detail: `${varName}.json()` },
        variableName: varName,
      };
    }
  }

  return null;
}

function findDeclarationInitializer(fromNode: Node, varName: string): Node | null {
  const scope = fromNode.getFirstAncestor(
    (a) =>
      Node.isFunctionDeclaration(a) ||
      Node.isFunctionExpression(a) ||
      Node.isArrowFunction(a) ||
      Node.isMethodDeclaration(a) ||
      Node.isSourceFile(a),
  );
  if (!scope) return null;

  for (const decl of scope.getDescendantsOfKind(SyntaxKind.VariableDeclaration)) {
    if (decl.getName() === varName) {
      const init = decl.getInitializer();
      if (init) return init;
    }
  }
  return null;
}

function getEnclosingScopeText(node: Node): string {
  const scope = node.getFirstAncestor(
    (a) =>
      Node.isFunctionDeclaration(a) ||
      Node.isFunctionExpression(a) ||
      Node.isArrowFunction(a) ||
      Node.isMethodDeclaration(a),
  );
  if (scope) return scope.getText();
  return node.getSourceFile().getFullText();
}

function evaluateCastSite(
  site: CastSite,
  scopeText: string,
  sourceFile: SourceFile,
  filePath: string,
): Finding | null {
  const { line, column } = sourceFile.getLineAndColumnAtPos(site.node.getStart());

  let matchedValidationForVariable = false;
  if (site.variableName) {
    const name = escapeRegExp(site.variableName);
    const validationCallFragment =
      `(?:(?<!JSON)\\.(?:parse|safeParse)\\s*\\(|\\.decode\\s*\\(|validateOrReject\\s*\\(|` +
      `\\bajv\\.compile\\s*\\(|validate\\s*\\(|\\b(?:is|validate|assert)[A-Z]\\w*\\s*\\()`;
    const varValidationPattern = new RegExp(
      `\\b${name}\\b[^;]{0,200}${validationCallFragment}` +
        `|${validationCallFragment}[^;]{0,200}\\b${name}\\b` +
        `|(?:is|validate|assert)[A-Z]\\w*\\s*\\(\\s*${name}\\s*\\)`,
    );
    matchedValidationForVariable = varValidationPattern.test(scopeText);
  }

  if (matchedValidationForVariable) {
    return null;
  }

  const anyValidationPresent = VALIDATION_CALL_PATTERN.test(scopeText);

  if (anyValidationPresent) {
    return {
      rule: "UC002",
      severity: "warning",
      file: filePath,
      line,
      column,
      sourceKind: site.source.kind,
      castedType: site.castedType,
      message:
        `Untrusted JSON source (${site.source.detail}) is cast "as ${site.castedType}", and a ` +
        "validation-shaped call exists somewhere in this function, but it does not clearly " +
        `apply to this value${site.variableName ? ` ("${site.variableName}")` : ""} before the ` +
        "cast. Verify the validation actually covers this value and runs before the cast is used.",
    };
  }

  return {
    rule: "UC001",
    severity: "blocker",
    file: filePath,
    line,
    column,
    sourceKind: site.source.kind,
    castedType: site.castedType,
    message:
      `Untrusted JSON source (${site.source.detail}) is cast "as ${site.castedType}" with no ` +
      "runtime validation (zod .parse()/.safeParse(), io-ts .decode(), class-validator " +
      "validate()/validateOrReject(), ajv, or a type-guard function) anywhere in the enclosing " +
      "function. The `as` assertion is compile-time only — it performs no runtime check, so a " +
      "differently-shaped payload will be trusted as-is.",
  };
}

function escapeRegExp(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}
