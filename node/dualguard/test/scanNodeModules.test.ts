import { describe, it, expect } from "vitest";
import { mkdtempSync, mkdirSync, writeFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { scanNodeModules } from "../src/scanNodeModules.js";

function writePkg(dir: string, name: string, version: string, hazardState: boolean): void {
  mkdirSync(join(dir, "dist"), { recursive: true });
  writeFileSync(
    join(dir, "package.json"),
    JSON.stringify({
      name,
      version,
      exports: {
        ".": { require: "./dist/index.cjs", import: "./dist/index.mjs" },
      },
    })
  );
  const cjs = hazardState
    ? `const cache = new Map();\nmodule.exports = { cache };\n`
    : `module.exports = { add: (a, b) => a + b };\n`;
  const mjs = hazardState
    ? `const cache = new Map();\nexport { cache };\n`
    : `export const add = (a, b) => a + b;\n`;
  writeFileSync(join(dir, "dist", "index.cjs"), cjs);
  writeFileSync(join(dir, "dist", "index.mjs"), mjs);
}

describe("scanNodeModules", () => {
  it("flags a package installed twice with dual entries", () => {
    const root = mkdtempSync(join(tmpdir(), "dualguard-test-"));
    try {
      const hoisted = join(root, "node_modules", "dep");
      writePkg(hoisted, "dep", "1.0.0", true);

      const nested = join(root, "node_modules", "consumer", "node_modules", "dep");
      writePkg(nested, "dep", "2.0.0", true);

      const result = scanNodeModules({ rootDir: root });
      const dup = result.findings.find((f) => f.kind === "duplicate-install");
      expect(dup).toBeDefined();
      expect(dup?.packageName).toBe("dep");

      const singleton = result.findings.filter((f) => f.kind === "split-entry-singleton-state");
      expect(singleton.length).toBe(2);
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  });

  it("does not flag a single install", () => {
    const root = mkdtempSync(join(tmpdir(), "dualguard-test-"));
    try {
      writePkg(join(root, "node_modules", "solo"), "solo", "1.0.0", true);
      const result = scanNodeModules({ rootDir: root });
      expect(result.findings.find((f) => f.kind === "duplicate-install")).toBeUndefined();
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  });

  it("handles a missing node_modules directory gracefully", () => {
    const root = mkdtempSync(join(tmpdir(), "dualguard-test-"));
    try {
      const result = scanNodeModules({ rootDir: root });
      expect(result.findings).toHaveLength(0);
      expect(result.packagesScanned).toBe(0);
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  });
});
