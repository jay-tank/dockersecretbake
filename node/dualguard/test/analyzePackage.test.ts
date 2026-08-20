import { describe, it, expect } from "vitest";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { analyzePackage } from "../src/analyzePackage.js";

const fixturesDir = join(fileURLToPath(import.meta.url), "..", "fixtures");

describe("analyzePackage", () => {
  it("flags a package with split entries and module-scope singleton state", () => {
    const result = analyzePackage({ packageDir: join(fixturesDir, "hazard-pkg") });
    expect(result.packageName).toBe("hazard-pkg");
    expect(result.findings).toHaveLength(1);
    expect(result.findings[0].kind).toBe("split-entry-singleton-state");
    expect(result.findings[0].severity).toBe("error");
  });

  it("does not flag a package with split entries but no shared state", () => {
    const result = analyzePackage({ packageDir: join(fixturesDir, "safe-pkg") });
    expect(result.packageName).toBe("safe-pkg");
    expect(result.findings).toHaveLength(0);
  });

  it("returns empty result for a directory with no package.json", () => {
    const result = analyzePackage({ packageDir: join(fixturesDir, "does-not-exist") });
    expect(result.packageName).toBeNull();
    expect(result.findings).toHaveLength(0);
  });
});
