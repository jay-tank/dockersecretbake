import path from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { analyze, UsageError } from "../src/analyze.js";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const fixturesDir = path.resolve(__dirname, "..", "examples", "fixtures");

describe("analyze", () => {
  it("finds an AS001 for a documented endpoint with no matching route", () => {
    const result = analyze({
      specPath: path.join(fixturesDir, "spec.yaml"),
      sourceDir: path.join(fixturesDir, "drift"),
    });

    const as001 = result.findings.filter((f) => f.rule === "AS001");
    expect(as001).toHaveLength(1);
    expect(as001[0].method).toBe("get");
    expect(as001[0].path).toBe("/admin/reports");
  });

  it("finds AS002s for routes with no matching spec entry", () => {
    const result = analyze({
      specPath: path.join(fixturesDir, "spec.yaml"),
      sourceDir: path.join(fixturesDir, "drift"),
    });

    const as002 = result.findings.filter((f) => f.rule === "AS002");
    expect(as002.map((f) => `${f.method} ${f.path}`).sort()).toEqual([
      "delete /users/:id",
      "get /internal/health",
    ]);
  });

  it("produces no findings for a fully-matching example, including param normalization", () => {
    const result = analyze({
      specPath: path.join(fixturesDir, "clean-spec.yaml"),
      sourceDir: path.join(fixturesDir, "clean"),
    });

    expect(result.findings).toHaveLength(0);
    expect(result.specOperations.length).toBeGreaterThan(0);
    expect(result.routeRegistrations.length).toBeGreaterThan(0);
  });

  it("suppresses an AS002 finding when it matches an --ignore-path glob", () => {
    const withoutIgnore = analyze({
      specPath: path.join(fixturesDir, "ignore-spec.yaml"),
      sourceDir: path.join(fixturesDir, "ignore"),
    });
    expect(withoutIgnore.findings.filter((f) => f.rule === "AS002")).toHaveLength(1);

    const withIgnore = analyze({
      specPath: path.join(fixturesDir, "ignore-spec.yaml"),
      sourceDir: path.join(fixturesDir, "ignore"),
      ignorePaths: ["/internal/*"],
    });
    expect(withIgnore.findings.filter((f) => f.rule === "AS002")).toHaveLength(0);
  });

  it("throws UsageError when the spec file does not exist", () => {
    expect(() =>
      analyze({ specPath: "/nonexistent/spec.yaml", sourceDir: path.join(fixturesDir, "clean") }),
    ).toThrow(UsageError);
  });

  it("throws UsageError when the spec file is unparseable", () => {
    expect(() =>
      analyze({
        specPath: path.join(fixturesDir, "bad-spec.json"),
        sourceDir: path.join(fixturesDir, "clean"),
      }),
    ).toThrow(UsageError);
  });

  it("throws UsageError when the source directory does not exist", () => {
    expect(() =>
      analyze({ specPath: path.join(fixturesDir, "spec.yaml"), sourceDir: "/nonexistent/dir" }),
    ).toThrow(UsageError);
  });
});
