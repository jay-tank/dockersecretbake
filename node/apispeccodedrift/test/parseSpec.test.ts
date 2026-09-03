import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { extractSpecOperations, loadSpecOperations, SpecParseError } from "../src/parseSpec.js";

function writeTempFile(name: string, content: string): string {
  const dir = mkdtempSync(join(tmpdir(), "apispeccodedrift-test-"));
  const filePath = join(dir, name);
  writeFileSync(filePath, content, "utf8");
  return filePath;
}

describe("extractSpecOperations", () => {
  it("extracts every method under every path", () => {
    const doc = {
      paths: {
        "/users": {
          get: { summary: "list" },
          post: { summary: "create" },
        },
        "/users/{id}": {
          get: { summary: "get one" },
          delete: { summary: "remove" },
        },
      },
    };

    const ops = extractSpecOperations(doc);
    expect(ops).toHaveLength(4);
    expect(ops.find((o) => o.method === "get" && o.rawPath === "/users")).toBeDefined();
    expect(ops.find((o) => o.method === "post" && o.rawPath === "/users")).toBeDefined();
    expect(ops.find((o) => o.method === "delete" && o.rawPath === "/users/{id}")).toBeDefined();
  });

  it("normalizes {param} paths", () => {
    const doc = { paths: { "/users/{id}": { get: {} } } };
    const ops = extractSpecOperations(doc);
    expect(ops[0].normalizedPath).toBe("/users/:id");
  });

  it("ignores non-HTTP-method keys under a path item (parameters, summary, etc.)", () => {
    const doc = {
      paths: {
        "/users": {
          summary: "user collection",
          parameters: [],
          get: {},
        },
      },
    };
    const ops = extractSpecOperations(doc);
    expect(ops).toHaveLength(1);
    expect(ops[0].method).toBe("get");
  });

  it("throws SpecParseError when there is no paths object", () => {
    expect(() => extractSpecOperations({ info: {} })).toThrow(SpecParseError);
  });

  it("throws SpecParseError when the root is not an object", () => {
    expect(() => extractSpecOperations("not an object")).toThrow(SpecParseError);
  });
});

describe("loadSpecOperations", () => {
  it("parses a JSON spec file", () => {
    const filePath = writeTempFile(
      "spec.json",
      JSON.stringify({ paths: { "/users": { get: {} } } }),
    );
    const ops = loadSpecOperations(filePath);
    expect(ops).toHaveLength(1);
    expect(ops[0].normalizedPath).toBe("/users");
  });

  it("parses a YAML spec file", () => {
    const filePath = writeTempFile(
      "spec.yaml",
      "paths:\n  /users/{id}:\n    get:\n      summary: get one\n",
    );
    const ops = loadSpecOperations(filePath);
    expect(ops).toHaveLength(1);
    expect(ops[0].normalizedPath).toBe("/users/:id");
  });

  it("throws SpecParseError for a nonexistent file", () => {
    expect(() => loadSpecOperations("/nonexistent/spec.json")).toThrow(SpecParseError);
  });

  it("throws SpecParseError for unparseable JSON", () => {
    const filePath = writeTempFile("bad.json", "{ not valid json,,, ");
    expect(() => loadSpecOperations(filePath)).toThrow(SpecParseError);
  });
});
