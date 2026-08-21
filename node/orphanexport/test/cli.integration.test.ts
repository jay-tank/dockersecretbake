import { describe, expect, it, beforeAll } from "vitest";
import { execFileSync } from "node:child_process";
import { existsSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = dirname(fileURLToPath(import.meta.url));
const packageRoot = join(__dirname, "..");
const cliPath = join(packageRoot, "dist", "cli.cjs");
const fixturesDir = join(packageRoot, "examples", "fixtures");

function runCli(args: string[]): { stdout: string; status: number } {
  try {
    const stdout = execFileSync("node", [cliPath, ...args], { encoding: "utf8" });
    return { stdout, status: 0 };
  } catch (err) {
    const e = err as { stdout?: string; status?: number };
    return { stdout: e.stdout ?? "", status: e.status ?? 1 };
  }
}

describe("orphanexport CLI (built binary, integration)", () => {
  beforeAll(() => {
    if (!existsSync(cliPath)) {
      throw new Error(
        `Built CLI not found at ${cliPath}. Run \`npm run build\` before the integration tests.`
      );
    }
  });

  it("exits 0 and reports no findings for the clean fixture", () => {
    const { stdout, status } = runCli([join(fixturesDir, "clean", "index.ts")]);
    expect(status).toBe(0);
    expect(stdout).toContain("no undocumented exports found");
  });

  it("exits 0 (non-strict default) but lists findings for the leaky fixture", () => {
    const { stdout, status } = runCli([join(fixturesDir, "leaky", "index.ts")]);
    expect(status).toBe(0);
    expect(stdout).toContain("Undocumented exports (2):");
    expect(stdout).toContain("buildInternalRequest");
    expect(stdout).toContain("DEFAULT_RETRIES");
  });

  it("exits 1 under --strict when undocumented exports exist", () => {
    const { status } = runCli([join(fixturesDir, "leaky", "index.ts"), "--strict"]);
    expect(status).toBe(1);
  });

  it("exits 0 under --strict for the clean fixture", () => {
    const { status } = runCli([join(fixturesDir, "clean", "index.ts"), "--strict"]);
    expect(status).toBe(0);
  });

  it("emits valid JSON with --json", () => {
    const { stdout, status } = runCli([join(fixturesDir, "leaky", "index.ts"), "--json"]);
    expect(status).toBe(0);
    const parsed = JSON.parse(stdout);
    expect(parsed.exportsChecked).toBe(4);
    expect(parsed.findings).toHaveLength(2);
    expect(parsed.findings.map((f: { name: string }) => f.name).sort()).toEqual([
      "DEFAULT_RETRIES",
      "buildInternalRequest",
    ]);
  });

  it("exits 2 when the entry point file does not exist", () => {
    const { status } = runCli([join(fixturesDir, "does-not-exist.ts")]);
    expect(status).toBe(2);
  });

  it("exits 2 with no arguments (usage error)", () => {
    const { status } = runCli([]);
    expect(status).toBe(2);
  });

  it("honors --docs-dir to scan additional markdown files", () => {
    // The leaky fixture's own docs-dir is empty in examples, so pointing
    // --docs-dir at the clean fixture folder (which has no mention of the
    // leaky exports either) should not change the finding count.
    const { stdout } = runCli([
      join(fixturesDir, "leaky", "index.ts"),
      "--docs-dir",
      join(fixturesDir, "clean"),
      "--json",
    ]);
    const parsed = JSON.parse(stdout);
    expect(parsed.findings).toHaveLength(2);
    expect(parsed.docSources.length).toBeGreaterThanOrEqual(2);
  });
});
