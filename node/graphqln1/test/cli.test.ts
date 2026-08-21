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

describe("graphqln1 CLI (built binary, integration)", () => {
  it("exits 0 with no findings on a clean plain resolver-map example", () => {
    const result = runCli("clean-plain.ts");
    expect(result.status).toBe(0);
    expect(result.stdout).toContain("no findings");
  });

  it("exits 1 with a GN001 finding on the N+1 example", () => {
    const result = runCli("n-plus-one.ts");
    expect(result.status).toBe(1);
    expect(result.stdout).toContain("GN001");
  });

  it("exits 0 (default) with a GN002 finding on the DataLoader-misuse example", () => {
    const result = runCli("dataloader-misuse.ts");
    expect(result.status).toBe(0);
    expect(result.stdout).toContain("GN002");
  });

  it("exits 1 with --strict on the DataLoader-misuse example", () => {
    const result = runCli("dataloader-misuse.ts", ["--strict"]);
    expect(result.status).toBe(1);
    expect(result.stdout).toContain("GN002");
  });

  it("exits 0 with no findings on the properly-batched clean example", () => {
    const result = runCli("batched-clean.ts");
    expect(result.status).toBe(0);
    expect(result.stdout).toContain("no findings");
  });

  it("emits valid JSON with --json", () => {
    const result = runCli("n-plus-one.ts", ["--json"]);
    expect(result.status).toBe(1);
    const parsed = JSON.parse(result.stdout);
    expect(parsed.blockerCount).toBeGreaterThanOrEqual(1);
    expect(parsed.findings[0].rule).toBe("GN001");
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
});
