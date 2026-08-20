/**
 * A structural shape extracted from either a Zod schema or a hand-written
 * TypeScript interface/type alias, normalized so the two can be compared.
 */
export type Shape =
  | { kind: "primitive"; name: "string" | "number" | "boolean" | "date" | "bigint" | "null" | "undefined" | "any" | "unknown" }
  | { kind: "literal"; value: string }
  | { kind: "enum"; values: string[] }
  | { kind: "array"; element: Shape }
  | { kind: "object"; props: Record<string, PropShape> }
  | { kind: "union"; options: Shape[] }
  | { kind: "unresolved"; reason: string };

export interface PropShape {
  type: Shape;
  optional: boolean;
}

export function isObjectShape(s: Shape): s is { kind: "object"; props: Record<string, PropShape> } {
  return s.kind === "object";
}
