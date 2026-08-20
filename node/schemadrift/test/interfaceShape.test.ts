import { describe, it, expect } from "vitest";
import * as ts from "typescript";
import { extractInterfaceShape } from "../src/interfaceShape.js";

function declOf(code: string): ts.InterfaceDeclaration | ts.TypeAliasDeclaration {
  const sf = ts.createSourceFile("t.ts", code, ts.ScriptTarget.Latest, true);
  return sf.statements[0] as ts.InterfaceDeclaration | ts.TypeAliasDeclaration;
}

describe("extractInterfaceShape", () => {
  it("parses an interface with an optional property", () => {
    const shape = extractInterfaceShape(declOf(`interface User { id: string; age?: number; }`));
    expect(shape).toEqual({
      kind: "object",
      props: {
        id: { type: { kind: "primitive", name: "string" }, optional: false },
        age: { type: { kind: "primitive", name: "number" }, optional: true },
      },
    });
  });

  it("parses a type alias with a union", () => {
    const shape = extractInterfaceShape(declOf(`type Status = { state: "a" | "b"; };`));
    expect(shape).toEqual({
      kind: "object",
      props: {
        state: {
          optional: false,
          type: { kind: "union", options: [{ kind: "literal", value: "a" }, { kind: "literal", value: "b" }] },
        },
      },
    });
  });

  it("parses arrays and Date", () => {
    const shape = extractInterfaceShape(declOf(`interface Log { tags: string[]; createdAt: Date; }`));
    expect(shape).toEqual({
      kind: "object",
      props: {
        tags: { type: { kind: "array", element: { kind: "primitive", name: "string" } }, optional: false },
        createdAt: { type: { kind: "primitive", name: "date" }, optional: false },
      },
    });
  });
});
