import { describe, expect, it } from "vitest";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { dirname } from "node:path";
import { analyze } from "../src/analyze.js";

const __dirname = dirname(fileURLToPath(import.meta.url));
const fixturesDir = join(__dirname, "..", "examples", "fixtures");

describe("analyze (fixture-driven)", () => {
  it("flags the two undocumented exports in the leaky fixture", () => {
    const result = analyze({ entryFile: join(fixturesDir, "leaky", "index.ts") });

    expect(result.exportsChecked).toBe(4);
    const flaggedNames = result.findings.map((f) => f.name).sort();
    expect(flaggedNames).toEqual(["DEFAULT_RETRIES", "buildInternalRequest"]);
    expect(result.readmeSources).toHaveLength(1);
    expect(result.readmeSources[0]).toContain("leaky");
  });

  it("finds no undocumented exports in the clean fixture", () => {
    const result = analyze({ entryFile: join(fixturesDir, "clean", "index.ts") });

    expect(result.exportsChecked).toBe(3);
    expect(result.findings).toEqual([]);
  });

  it("respects an explicit --readme override path", () => {
    const result = analyze({
      entryFile: join(fixturesDir, "leaky", "index.ts"),
      readmePath: join(fixturesDir, "clean", "README.md"),
    });
    // Pointed at a README that mentions none of the leaky fixture's names:
    // every export should come back undocumented.
    expect(result.findings).toHaveLength(4);
  });
});
