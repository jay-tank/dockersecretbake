import { describe, it, expect } from "vitest";
import { compareShapes } from "../src/compare.js";
import type { Shape } from "../src/shape.js";

const str: Shape = { kind: "primitive", name: "string" };
const num: Shape = { kind: "primitive", name: "number" };

describe("compareShapes", () => {
  it("reports no violations for identical object shapes", () => {
    const a: Shape = { kind: "object", props: { id: { type: str, optional: false } } };
    const b: Shape = { kind: "object", props: { id: { type: str, optional: false } } };
    expect(compareShapes(a, b)).toEqual([]);
  });

  it("reports a field present in the interface but missing from the schema", () => {
    const schema: Shape = { kind: "object", props: { id: { type: str, optional: false } } };
    const iface: Shape = {
      kind: "object",
      props: { id: { type: str, optional: false }, nickname: { type: str, optional: false } },
    };
    const violations = compareShapes(schema, iface);
    expect(violations).toEqual([{ kind: "missing-in-schema", path: "nickname", interfaceType: "string" }]);
  });

  it("reports a field present in the schema but missing from the interface", () => {
    const schema: Shape = {
      kind: "object",
      props: { id: { type: str, optional: false }, email: { type: str, optional: false } },
    };
    const iface: Shape = { kind: "object", props: { id: { type: str, optional: false } } };
    const violations = compareShapes(schema, iface);
    expect(violations).toEqual([{ kind: "missing-in-interface", path: "email", schemaType: "string" }]);
  });

  it("reports an optional mismatch", () => {
    const schema: Shape = { kind: "object", props: { age: { type: num, optional: true } } };
    const iface: Shape = { kind: "object", props: { age: { type: num, optional: false } } };
    const violations = compareShapes(schema, iface);
    expect(violations).toEqual([
      { kind: "optional-mismatch", path: "age", schemaOptional: true, interfaceOptional: false },
    ]);
  });

  it("reports a type mismatch", () => {
    const schema: Shape = { kind: "object", props: { age: { type: num, optional: false } } };
    const iface: Shape = { kind: "object", props: { age: { type: str, optional: false } } };
    const violations = compareShapes(schema, iface);
    expect(violations).toEqual([{ kind: "type-mismatch", path: "age", schemaType: "number", interfaceType: "string" }]);
  });

  it("recurses into nested objects", () => {
    const schema: Shape = {
      kind: "object",
      props: { addr: { type: { kind: "object", props: { city: { type: str, optional: false } } }, optional: false } },
    };
    const iface: Shape = {
      kind: "object",
      props: { addr: { type: { kind: "object", props: { city: { type: num, optional: false } } }, optional: false } },
    };
    const violations = compareShapes(schema, iface);
    expect(violations).toEqual([
      { kind: "type-mismatch", path: "addr.city", schemaType: "string", interfaceType: "number" },
    ]);
  });

  it("treats an enum and an equivalent union-of-literals as equivalent", () => {
    const schema: Shape = { kind: "object", props: { s: { type: { kind: "enum", values: ["a", "b"] }, optional: false } } };
    const iface: Shape = {
      kind: "object",
      props: {
        s: {
          type: { kind: "union", options: [{ kind: "literal", value: "a" }, { kind: "literal", value: "b" }] },
          optional: false,
        },
      },
    };
    expect(compareShapes(schema, iface)).toEqual([]);
  });

  it("does not false-positive on unresolved shapes", () => {
    const schema: Shape = { kind: "unresolved", reason: "x" };
    const iface: Shape = { kind: "object", props: { id: { type: str, optional: false } } };
    expect(compareShapes(schema, iface)).toEqual([]);
  });
});
