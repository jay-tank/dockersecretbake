import { describe, it, expect } from "vitest";
import { checkDrift } from "../src/checkDrift.js";

describe("checkDrift", () => {
  it("finds no drift when the schema and interface agree", () => {
    const text = `
      const UserSchema = z.object({ id: z.string(), age: z.number().optional() });
      interface User { id: string; age?: number; }
    `;
    const result = checkDrift([{ fileName: "user.ts", text }]);
    expect(result.pairsChecked).toBe(1);
    expect(result.reports).toEqual([]);
  });

  it("finds drift when a field was added to the interface but not the schema", () => {
    const text = `
      const UserSchema = z.object({ id: z.string() });
      interface User { id: string; email: string; }
    `;
    const result = checkDrift([{ fileName: "user.ts", text }]);
    expect(result.pairsChecked).toBe(1);
    expect(result.reports).toHaveLength(1);
    expect(result.reports[0].violations).toEqual([
      { kind: "missing-in-schema", path: "email", interfaceType: "string" },
    ]);
  });

  it("finds drift across two files sharing a base name", () => {
    const schemaFile = { fileName: "schema.ts", text: `const OrderSchema = z.object({ id: z.string(), total: z.number() });` };
    const typeFile = { fileName: "types.ts", text: `interface Order { id: string; total: string; }` };
    const result = checkDrift([schemaFile, typeFile]);
    expect(result.pairsChecked).toBe(1);
    expect(result.reports[0].violations).toEqual([
      { kind: "type-mismatch", path: "total", schemaType: "number", interfaceType: "string" },
    ]);
  });

  it("ignores unrelated types without a matching schema", () => {
    const text = `interface Standalone { id: string; }`;
    const result = checkDrift([{ fileName: "x.ts", text }]);
    expect(result.pairsChecked).toBe(0);
    expect(result.reports).toEqual([]);
  });
});
