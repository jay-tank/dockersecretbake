import { describe, it, expect } from "vitest";
import * as ts from "typescript";
import { extractZodShape } from "../src/zodShape.js";

function exprOf(code: string): ts.Expression {
  const sf = ts.createSourceFile("t.ts", `const x = ${code};`, ts.ScriptTarget.Latest, true);
  const stmt = sf.statements[0] as ts.VariableStatement;
  return stmt.declarationList.declarations[0].initializer!;
}

describe("extractZodShape", () => {
  it("parses primitives", () => {
    expect(extractZodShape(exprOf(`z.string()`))).toEqual({ kind: "primitive", name: "string" });
    expect(extractZodShape(exprOf(`z.number()`))).toEqual({ kind: "primitive", name: "number" });
    expect(extractZodShape(exprOf(`z.boolean()`))).toEqual({ kind: "primitive", name: "boolean" });
  });

  it("parses an object with an optional field", () => {
    const shape = extractZodShape(exprOf(`z.object({ id: z.string(), age: z.number().optional() })`));
    expect(shape).toEqual({
      kind: "object",
      props: {
        id: { type: { kind: "primitive", name: "string" }, optional: false },
        age: { type: { kind: "primitive", name: "number" }, optional: true },
      },
    });
  });

  it("parses nullable as a union with null", () => {
    const shape = extractZodShape(exprOf(`z.string().nullable()`));
    expect(shape).toEqual({
      kind: "union",
      options: [{ kind: "primitive", name: "string" }, { kind: "primitive", name: "null" }],
    });
  });

  it("parses arrays", () => {
    const shape = extractZodShape(exprOf(`z.array(z.string())`));
    expect(shape).toEqual({ kind: "array", element: { kind: "primitive", name: "string" } });
  });

  it("parses enums", () => {
    const shape = extractZodShape(exprOf(`z.enum(["a", "b"])`));
    expect(shape).toEqual({ kind: "enum", values: ["a", "b"] });
  });

  it("parses nested objects", () => {
    const shape = extractZodShape(exprOf(`z.object({ addr: z.object({ city: z.string() }) })`));
    expect(shape).toEqual({
      kind: "object",
      props: {
        addr: {
          optional: false,
          type: { kind: "object", props: { city: { type: { kind: "primitive", name: "string" }, optional: false } } },
        },
      },
    });
  });

  it("treats .default() as not affecting optionality of the underlying type report", () => {
    const shape = extractZodShape(exprOf(`z.string().default("x")`));
    expect(shape).toEqual({ kind: "primitive", name: "string" });
  });

  it("returns undefined for non-call expressions", () => {
    expect(extractZodShape(exprOf(`someVar`))).toBeUndefined();
  });
});
