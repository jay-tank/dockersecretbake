import { describe, expect, it } from "vitest";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { scan, UsageError } from "../src/scan.js";

const __dirname = dirname(fileURLToPath(import.meta.url));
const fixturesDir = join(__dirname, "..", "examples", "fixtures");

describe("scan", () => {
  it("classifies direct vs transitive dependencies correctly", () => {
    const result = scan({ projectDir: join(fixturesDir, "sample-project") });

    expect(result.packagesScanned).toBe(6);
    expect(result.directCount).toBe(3); // direct-with-postinstall, @scope/scoped-native, denylisted-pkg
    expect(result.transitiveCount).toBe(2); // nested-transitive, transitive-with-preinstall

    const byName = Object.fromEntries(result.entries.map((e) => [e.name, e]));
    expect(byName["direct-with-postinstall"].relationship).toBe("direct");
    expect(byName["@scope/scoped-native"].relationship).toBe("direct");
    expect(byName["denylisted-pkg"].relationship).toBe("direct");
    expect(byName["nested-transitive"].relationship).toBe("transitive");
    expect(byName["transitive-with-preinstall"].relationship).toBe("transitive");
    expect(byName["direct-clean"]).toBeUndefined();
  });

  it("does not flag denylisted-pkg specially without a deny list (still IS002)", () => {
    const result = scan({ projectDir: join(fixturesDir, "sample-project") });
    const finding = result.findings.find((f) => f.entry.name === "denylisted-pkg");
    expect(finding?.rule).toBe("IS002");
  });

  it("applies a deny list to override the finding rule", () => {
    const result = scan({
      projectDir: join(fixturesDir, "sample-project"),
      denyList: ["denylisted-pkg"],
    });
    const finding = result.findings.find((f) => f.entry.name === "denylisted-pkg");
    expect(finding?.rule).toBe("DENYLISTED");
    expect(finding?.severity).toBe("error");
  });

  it("reports no entries for a clean project", () => {
    const result = scan({ projectDir: join(fixturesDir, "clean-project") });
    expect(result.entries).toEqual([]);
    expect(result.findings).toEqual([]);
  });

  it("throws UsageError when project directory does not exist", () => {
    expect(() => scan({ projectDir: join(fixturesDir, "does-not-exist") })).toThrow(UsageError);
  });

  it("throws UsageError when node_modules is missing", () => {
    expect(() => scan({ projectDir: join(fixturesDir, "no-node-modules-project") })).toThrow(UsageError);
  });
});
