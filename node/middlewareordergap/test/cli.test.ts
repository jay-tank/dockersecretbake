import { execFileSync } from "node:child_process";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const packageRoot = path.resolve(__dirname, "..");
const cliBin = path.join(packageRoot, "dist", "cli.cjs");
const fixturesDir = path.join(packageRoot, "examples", "fixtures");

function runCli(fixture: string, extraArgs: string[] = []) {
  try {
    const stdout = execFileSync(
      process.execPath,
      [cliBin, path.join(fixturesDir, fixture), ...extraArgs],
      { encoding: "utf8" },
    );
    return { stdout, status: 0 };
  } catch (err) {
    const e = err as { stdout?: string; stderr?: string; status?: number };
    return { stdout: e.stdout ?? "", stderr: e.stderr ?? "", status: e.status ?? -1 };
  }
}

describe("middlewareordergap CLI (built binary, integration)", () => {
  it("exits 1 with an MO001 finding on the route-before-helmet example", () => {
    const result = runCli("mo001-route-before-helmet.ts");
    expect(result.status).toBe(1);
    expect(result.stdout).toContain("MO001");
    expect(result.stdout).toContain("/admin");
    expect(result.stdout).not.toMatch(/MO001.*\/status/s);
  });

  it("exits 0 (default) with only an MO002 finding on the route-before-rate-limit example", () => {
    const result = runCli("mo002-route-before-rate-limit.ts");
    expect(result.status).toBe(0);
    expect(result.stdout).toContain("MO002");
    expect(result.stdout).not.toContain("MO001");
  });

  it("exits 1 with --strict on the route-before-rate-limit example", () => {
    const result = runCli("mo002-route-before-rate-limit.ts", ["--strict"]);
    expect(result.status).toBe(1);
    expect(result.stdout).toContain("MO002");
  });

  it("exits 0 with no findings on the clean example", () => {
    const result = runCli("clean.ts");
    expect(result.status).toBe(0);
    expect(result.stdout).toContain("no findings");
  });

  it("exits 0 with no findings when only unrelated middleware precedes a route", () => {
    const result = runCli("unrelated-middleware.ts");
    expect(result.status).toBe(0);
    expect(result.stdout).toContain("no findings");
  });

  it("emits valid JSON with --json", () => {
    const result = runCli("mo001-route-before-helmet.ts", ["--json"]);
    expect(result.status).toBe(1);
    const parsed = JSON.parse(result.stdout);
    expect(parsed.blockerCount).toBeGreaterThanOrEqual(1);
    expect(parsed.findings[0].rule).toBe("MO001");
  });

  it("exits 2 on a usage error (no files given)", () => {
    let status: number;
    try {
      execFileSync(process.execPath, [cliBin], { encoding: "utf8" });
      status = 0;
    } catch (err) {
      status = (err as { status?: number }).status ?? -1;
    }
    expect(status).toBe(2);
  });

  it("exits 2 when the file has no Express-shaped app/router at all", () => {
    let status: number;
    let stderr = "";
    try {
      execFileSync(process.execPath, [cliBin, path.join(fixturesDir, "auth.ts")], {
        encoding: "utf8",
      });
      status = 0;
    } catch (err) {
      const e = err as { status?: number; stderr?: string };
      status = e.status ?? -1;
      stderr = e.stderr ?? "";
    }
    expect(status).toBe(2);
    expect(stderr).toContain("No Express-shaped");
  });
});
