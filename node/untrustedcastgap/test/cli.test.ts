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

describe("untrustedcastgap CLI (built binary, integration)", () => {
  it("exits 1 with a UC001 finding on the fetch().json()-cast fixture", () => {
    const result = runCli("uc001-fetch-cast.ts");
    expect(result.status).toBe(1);
    expect(result.stdout).toContain("UC001");
  });

  it("exits 0 with no findings on the properly zod-validated fixture", () => {
    const result = runCli("clean-zod-validated.ts");
    expect(result.status).toBe(0);
    expect(result.stdout).toContain("no findings");
  });

  it("exits 0 (default) with a UC002 finding on the unwired-validation fixture", () => {
    const result = runCli("uc002-unwired-validation.ts");
    expect(result.status).toBe(0);
    expect(result.stdout).toContain("UC002");
  });

  it("exits 1 with --strict on the unwired-validation fixture", () => {
    const result = runCli("uc002-unwired-validation.ts", ["--strict"]);
    expect(result.status).toBe(1);
    expect(result.stdout).toContain("UC002");
  });

  it("exits 0 with no findings on the as-const/as-any fixture", () => {
    const result = runCli("clean-non-specific-casts.ts");
    expect(result.status).toBe(0);
    expect(result.stdout).toContain("no findings");
  });

  it("emits valid JSON with --json", () => {
    const result = runCli("uc001-fetch-cast.ts", ["--json"]);
    expect(result.status).toBe(1);
    const parsed = JSON.parse(result.stdout);
    expect(parsed.blockerCount).toBeGreaterThanOrEqual(1);
    expect(parsed.findings[0].rule).toBe("UC001");
  });

  it("exits 2 with a usage error on unknown flag", () => {
    const result = runCli("uc001-fetch-cast.ts", ["--bogus"]);
    expect(result.status).toBe(2);
  });

  it("exits 2 when no files given", () => {
    try {
      execFileSync(process.execPath, [cliBin], { encoding: "utf8" });
      throw new Error("expected non-zero exit");
    } catch (err) {
      const e = err as { status?: number };
      expect(e.status).toBe(2);
    }
  });

  it("prints help text with --help", () => {
    const result = runCli("uc001-fetch-cast.ts", ["--help"]);
    expect(result.status).toBe(0);
    expect(result.stdout).toContain("Usage:");
  });
});
