import { describe, expect, it } from "vitest";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { scan } from "../src/scan.js";
import { formatJson, formatText } from "../src/report.js";

const __dirname = dirname(fileURLToPath(import.meta.url));
const fixturesDir = join(__dirname, "..", "examples", "fixtures");

describe("report formatting", () => {
  it("formatText groups findings by direct vs transitive", () => {
    const result = scan({ projectDir: join(fixturesDir, "sample-project") });
    const text = formatText(result);
    expect(text).toContain("Direct dependencies with install scripts (3):");
    expect(text).toContain("Transitive dependencies with install scripts (2):");
    expect(text).toContain("direct-with-postinstall");
    expect(text).toContain("nested-transitive");
  });

  it("formatJson produces valid, complete JSON", () => {
    const result = scan({ projectDir: join(fixturesDir, "sample-project") });
    const parsed = JSON.parse(formatJson(result));
    expect(parsed.packagesScanned).toBe(6);
    expect(parsed.entries).toHaveLength(5);
    expect(parsed.findings).toHaveLength(5);
  });
});
