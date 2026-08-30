import { describe, expect, it, beforeAll } from "vitest";
import { execFileSync } from "node:child_process";
import { existsSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = dirname(fileURLToPath(import.meta.url));
const packageRoot = join(__dirname, "..");
const cliPath = join(packageRoot, "dist", "cli.cjs");
const fixturesDir = join(packageRoot, "examples", "fixtures");
const sampleProject = join(fixturesDir, "sample-project");
const cleanProject = join(fixturesDir, "clean-project");

function runCli(args: string[]): { stdout: string; stderr: string; status: number } {
  try {
    const stdout = execFileSync("node", [cliPath, ...args], { encoding: "utf8" });
    return { stdout, stderr: "", status: 0 };
  } catch (err) {
    const e = err as { stdout?: string; stderr?: string; status?: number };
    return { stdout: e.stdout ?? "", stderr: e.stderr ?? "", status: e.status ?? 1 };
  }
}

describe("npminstallscriptgap CLI (built binary, integration)", () => {
  beforeAll(() => {
    if (!existsSync(cliPath)) {
      throw new Error(`Built CLI not found at ${cliPath}. Run \`npm run build\` before the integration tests.`);
    }
  });

  it("exits 0 and reports no findings for the clean fixture project", () => {
    const { stdout, status } = runCli([cleanProject]);
    expect(status).toBe(0);
    expect(stdout).toContain("no preinstall/install/postinstall scripts found");
  });

  it("exits 0 (report-only default) and groups direct vs transitive for the sample project", () => {
    const { stdout, status } = runCli([sampleProject]);
    expect(status).toBe(0);
    expect(stdout).toContain("Direct dependencies with install scripts (3):");
    expect(stdout).toContain("direct-with-postinstall");
    expect(stdout).toContain("@scope/scoped-native");
    expect(stdout).toContain("Transitive dependencies with install scripts (2):");
    expect(stdout).toContain("nested-transitive");
    expect(stdout).toContain("transitive-with-preinstall");
  });

  it("exits 1 under --strict when findings exist", () => {
    const { status } = runCli([sampleProject, "--strict"]);
    expect(status).toBe(1);
  });

  it("exits 0 under --strict for the clean project", () => {
    const { status } = runCli([cleanProject, "--strict"]);
    expect(status).toBe(0);
  });

  it("emits valid JSON with --json", () => {
    const { stdout, status } = runCli([sampleProject, "--json"]);
    expect(status).toBe(0);
    const parsed = JSON.parse(stdout);
    expect(parsed.packagesScanned).toBe(6);
    expect(parsed.directCount).toBe(3);
    expect(parsed.transitiveCount).toBe(2);
    expect(parsed.entries).toHaveLength(5);
  });

  it("exits 1 regardless of --strict when a deny-listed package is found", () => {
    const { status, stdout } = runCli([
      sampleProject,
      "--deny-list",
      join(fixturesDir, "deny-list.txt"),
    ]);
    expect(status).toBe(1);
    expect(stdout).toContain("Deny-listed packages found (1):");
    expect(stdout).toContain("denylisted-pkg");
  });

  it("exits 2 when the project directory does not exist", () => {
    const { status, stderr } = runCli([join(fixturesDir, "does-not-exist")]);
    expect(status).toBe(2);
    expect(stderr).toContain("project directory not found");
  });

  it("exits 2 when node_modules is missing", () => {
    const { status, stderr } = runCli([join(fixturesDir, "no-node-modules-project")]);
    expect(status).toBe(2);
    expect(stderr).toContain("no node_modules/ found");
  });

  it("exits 2 with no arguments (usage error)", () => {
    const { status } = runCli([]);
    expect(status).toBe(2);
  });

  it("exits 2 when the deny-list file does not exist", () => {
    const { status, stderr } = runCli([sampleProject, "--deny-list", join(fixturesDir, "no-such-file.txt")]);
    expect(status).toBe(2);
    expect(stderr).toContain("deny-list file not found");
  });
});
