import { describe, expect, it } from "vitest";
import { generateMigrationGuide, parseSchema } from "../src/index.js";

describe("generateMigrationGuide", () => {
  it("produces a full markdown guide covering all v0.1 change kinds", () => {
    const before = {
      timeout: { type: "number", required: false },
      apiSecret: { type: "string", required: true },
    };
    const after = {
      timeoutMs: { type: "number", required: false },
      apiSecret: { type: "string", required: true },
      retries: { type: "number", required: true, default: 3 },
    };

    const guide = generateMigrationGuide(before, after);

    expect(guide.changes).toHaveLength(3);
    expect(guide.notes).toHaveLength(3);
    expect(guide.markdown).toContain("## Migration Guide");
    expect(guide.markdown).toContain("timeout");
    expect(guide.markdown).toContain("retries");
  });

  it("returns an empty-change guide for identical schemas", () => {
    const schema = { a: { type: "string" } };
    const guide = generateMigrationGuide(schema, { ...schema });
    expect(guide.changes).toEqual([]);
    expect(guide.summary).toMatch(/no structural changes/i);
  });
});

describe("parseSchema", () => {
  it("parses JSON text", () => {
    const schema = parseSchema('{"timeout": {"type": "number"}}');
    expect(schema.timeout.type).toBe("number");
  });

  it("parses YAML text", () => {
    const schema = parseSchema("timeout:\n  type: number\n  required: true\n");
    expect(schema.timeout).toEqual({ type: "number", required: true });
  });

  it("rejects a non-object top level", () => {
    expect(() => parseSchema("[1, 2, 3]")).toThrow();
  });
});
