import { describe, expect, it } from "vitest";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { walkNodeModules } from "../src/walker.js";

const __dirname = dirname(fileURLToPath(import.meta.url));
const fixturesDir = join(__dirname, "..", "examples", "fixtures");

describe("walkNodeModules", () => {
  it("finds top-level, scoped, and nested-transitive packages", () => {
    const projectDir = join(fixturesDir, "sample-project");
    const packages = walkNodeModules(projectDir, join(projectDir, "node_modules"));
    const names = packages.map((p) => p.name).sort();

    expect(names).toEqual(
      [
        "@scope/scoped-native",
        "denylisted-pkg",
        "direct-clean",
        "direct-with-postinstall",
        "nested-transitive",
        "transitive-with-preinstall",
      ].sort()
    );
  });

  it("captures each package's scripts block", () => {
    const projectDir = join(fixturesDir, "sample-project");
    const packages = walkNodeModules(projectDir, join(projectDir, "node_modules"));
    const scoped = packages.find((p) => p.name === "@scope/scoped-native");
    expect(scoped?.scripts.install).toBe("node-gyp rebuild");

    const nested = packages.find((p) => p.name === "nested-transitive");
    expect(nested?.scripts.postinstall).toBe("node ./setup.js");
    expect(nested?.relPath).toContain(join("node_modules", "@scope", "scoped-native", "node_modules", "nested-transitive"));
  });

  it("returns an empty array for a missing node_modules directory", () => {
    const packages = walkNodeModules("/nonexistent", "/nonexistent/node_modules");
    expect(packages).toEqual([]);
  });
});
