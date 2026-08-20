import { describe, expect, it } from "vitest";
import { loadModule } from "../src/loadModule.js";
import { checkDrift } from "../src/checkDrift.js";

describe("loadModule", () => {
  it("loads a real ESM file's exports as a plain object", async () => {
    const mod = await loadModule("test/fixtures/realUserService.js");
    expect(typeof mod.getUser).toBe("function");
    expect(mod.DEFAULT_ROLE).toBe("member");
  });

  it("integrates with checkDrift end-to-end against a drifted mock fixture", async () => {
    const [real, mock] = await Promise.all([
      loadModule("test/fixtures/realUserService.js"),
      loadModule("test/fixtures/mockUserServiceDrifted.js"),
    ]);
    const findings = checkDrift(real, mock);
    const kinds = findings.map((f) => f.kind).sort();
    expect(kinds).toEqual(["arity-mismatch", "missing-export", "stale-export"]);
  });

  it("integrates with checkDrift end-to-end against a clean mock fixture (no false positives)", async () => {
    const [real, mock] = await Promise.all([
      loadModule("test/fixtures/realUserService.js"),
      loadModule("test/fixtures/mockUserServiceClean.js"),
    ]);
    expect(checkDrift(real, mock)).toEqual([]);
  });
});
