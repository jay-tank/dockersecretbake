import * as ts from "typescript";
import type { Shape, PropShape } from "./shape.js";

/**
 * Converts a hand-written `interface X { ... }` or `type X = { ... }`
 * declaration into a normalized Shape for comparison against a Zod schema.
 */
export function extractInterfaceShape(
  decl: ts.InterfaceDeclaration | ts.TypeAliasDeclaration
): Shape {
  if (ts.isInterfaceDeclaration(decl)) {
    return shapeFromMembers(decl.members);
  }
  return shapeFromTypeNode(decl.type);
}

function shapeFromMembers(members: ts.NodeArray<ts.TypeElement>): Shape {
  const props: Record<string, PropShape> = {};
  for (const member of members) {
    if (!ts.isPropertySignature(member) || !member.name || !member.type) continue;
    const key = member.name.getText().replace(/^["']|["']$/g, "");
    const optional = member.questionToken !== undefined;
    props[key] = { type: shapeFromTypeNode(member.type), optional };
  }
  return { kind: "object", props };
}

function shapeFromTypeNode(node: ts.TypeNode): Shape {
  if (ts.isTypeLiteralNode(node)) {
    return shapeFromMembers(node.members);
  }
  if (ts.isArrayTypeNode(node)) {
    return { kind: "array", element: shapeFromTypeNode(node.elementType) };
  }
  if (ts.isUnionTypeNode(node)) {
    return { kind: "union", options: node.types.map(shapeFromTypeNode) };
  }
  if (ts.isLiteralTypeNode(node)) {
    const lit = node.literal;
    if (ts.isStringLiteral(lit) || ts.isNumericLiteral(lit)) {
      return { kind: "literal", value: lit.text };
    }
    if (lit.kind === ts.SyntaxKind.NullKeyword) {
      return { kind: "primitive", name: "null" };
    }
    return { kind: "unresolved", reason: "unsupported literal type" };
  }
  if (ts.isParenthesizedTypeNode(node)) {
    return shapeFromTypeNode(node.type);
  }

  switch (node.kind) {
    case ts.SyntaxKind.StringKeyword:
      return { kind: "primitive", name: "string" };
    case ts.SyntaxKind.NumberKeyword:
      return { kind: "primitive", name: "number" };
    case ts.SyntaxKind.BooleanKeyword:
      return { kind: "primitive", name: "boolean" };
    case ts.SyntaxKind.BigIntKeyword:
      return { kind: "primitive", name: "bigint" };
    case ts.SyntaxKind.UndefinedKeyword:
      return { kind: "primitive", name: "undefined" };
    case ts.SyntaxKind.NullKeyword:
      return { kind: "primitive", name: "null" };
    case ts.SyntaxKind.AnyKeyword:
      return { kind: "primitive", name: "any" };
    case ts.SyntaxKind.UnknownKeyword:
      return { kind: "primitive", name: "unknown" };
  }

  if (ts.isTypeReferenceNode(node)) {
    const name = node.typeName.getText();
    if (name === "Date") return { kind: "primitive", name: "date" };
    if (name === "Array" && node.typeArguments?.[0]) {
      return { kind: "array", element: shapeFromTypeNode(node.typeArguments[0]) };
    }
    return { kind: "unresolved", reason: `unsupported type reference '${name}'` };
  }

  return { kind: "unresolved", reason: `unsupported type node (kind ${node.kind})` };
}
