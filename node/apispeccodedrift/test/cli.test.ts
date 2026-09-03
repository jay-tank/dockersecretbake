import { execFileSync } from "node:child_process";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const packageRoot = path.resolve(__dirname, "..");
const cliBin = path.join(packageRoot, "dist", "cli.cjs");
const fixturesDir = path.join(packageRoot, "examples", "fixtures");

function runCli(args: string[]) {
  try {
    const stdout = execFileSync(process.execPath, [cliBin, ...args], { encoding: "utf8" });
    return { stdout, status: 0 };
  } catch (err) {
    const e = err as { stdout?: string; stderr?: string; status?: number };
    return { stdout: e.stdout ?? "", stderr: e.stderr ?? "", status: e.status ?? -1 };
  }
}

describe("apispeccodedrift CLI (built binary, integration)", () => {
  it("exits 1 with an AS001 finding and an AS002 finding on the drift example", () => {
    const result = runCli([path.join(fixturesDir, "spec.yaml"), path.join(fixturesDir, "drift")]);
    expect(result.status).toBe(1);
    expect(result.stdout).toContain("AS001");
    expect(result.stdout).toContain("/admin/reports");
    expect(result.stdout).toContain("AS002");
    expect(result.stdout).toContain("/users/:id");
  });

  it("exits 0 with no findings on the clean example (including param normalization)", () => {
    const result = runCli([
      path.join(fixturesDir, "clean-spec.yaml"),
      path.join(fixturesDir, "clean"),
    ]);
    expect(result.status).toBe(0);
    expect(result.stdout).toContain("no findings");
  });

  it("--ignore-path suppresses an AS002 finding and exits 0", () => {
    const withoutIgnore = runCli([
      path.join(fixturesDir, "ignore-spec.yaml"),
      path.join(fixturesDir, "ignore"),
    ]);
    expect(withoutIgnore.status).toBe(0); // AS002 alone doesn't fail without --strict
    expect(withoutIgnore.stdout).toContain("AS002");

    const withIgnore = runCli([
      path.join(fixturesDir, "ignore-spec.yaml"),
      path.join(fixturesDir, "ignore"),
      "--ignore-path",
      "/internal/*",
    ]);
    expect(withIgnore.status).toBe(0);
    expect(withIgnore.stdout).toContain("no findings");
  });

  it("--strict promotes an AS002-only result to exit 1", () => {
    const result = runCli([
      path.join(fixturesDir, "ignore-spec.yaml"),
      path.join(fixturesDir, "ignore"),
      "--strict",
    ]);
    expect(result.status).toBe(1);
    expect(result.stdout).toContain("AS002");
  });

  it("emits valid JSON with --json", () => {
    const result = runCli([
      path.join(fixturesDir, "spec.yaml"),
      path.join(fixturesDir, "drift"),
      "--json",
    ]);
    expect(result.status).toBe(1);
    const parsed = JSON.parse(result.stdout);
    expect(parsed.blockerCount).toBe(1);
    expect(parsed.warningCount).toBe(2);
    expect(parsed.findings.some((f: { rule: string }) => f.rule === "AS001")).toBe(true);
  });

  it("exits 2 when the spec file does not exist", () => {
    const result = runCli(["/nonexistent/spec.yaml", path.join(fixturesDir, "clean")]);
    expect(result.status).toBe(2);
    expect(result.stderr).toContain("not found");
  });

  it("exits 2 when the spec file is unparseable", () => {
    const result = runCli([path.join(fixturesDir, "bad-spec.json"), path.join(fixturesDir, "clean")]);
    expect(result.status).toBe(2);
  });

  it("exits 2 when the source directory does not exist", () => {
    const result = runCli([path.join(fixturesDir, "spec.yaml"), "/nonexistent/dir"]);
    expect(result.status).toBe(2);
    expect(result.stderr).toContain("not found");
  });

  it("exits 2 with no arguments given", () => {
    const result = runCli([]);
    expect(result.status).toBe(2);
  });

  it("prints help with --help and exits 0", () => {
    const result = runCli(["--help"]);
    expect(result.status).toBe(0);
    expect(result.stdout).toContain("Usage:");
  });
});
