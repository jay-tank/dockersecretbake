import { describe, expect, it, vi, afterEach } from "vitest";
import { fileURLToPath } from "node:url";
import { dirname, join } from "node:path";
import { run } from "../src/cli.js";

const __dirname = dirname(fileURLToPath(import.meta.url));
const originalCwd = process.cwd();

afterEach(() => {
  process.chdir(originalCwd);
});

describe("cli run()", () => {
  it("exits 1 and prints stale references for a fixture with stale scripts", () => {
    process.chdir(join(__dirname, "fixtures", "stale-readme"));
    const logs: string[] = [];
    vi.spyOn(process.stdout, "write").mockImplementation((chunk) => {
      logs.push(String(chunk));
      return true;
    });

    const code = run(["README.md"]);

    expect(code).toBe(1);
    const output = logs.join("");
    expect(output).toContain("deploy");
    expect(output).toContain("format");
    expect(output).not.toContain("`npm run build`");

    vi.restoreAllMocks();
  });

  it("exits 0 for a fixture with no stale references", () => {
    process.chdir(join(__dirname, "fixtures", "clean-readme"));
    vi.spyOn(process.stdout, "write").mockImplementation(() => true);

    const code = run(["README.md"]);

    expect(code).toBe(0);

    vi.restoreAllMocks();
  });

  it("exits 2 when the docs file does not exist", () => {
    process.chdir(join(__dirname, "fixtures", "clean-readme"));
    vi.spyOn(process.stderr, "write").mockImplementation(() => true);

    const code = run(["MISSING.md"]);

    expect(code).toBe(2);

    vi.restoreAllMocks();
  });

  it("prints help and exits 0 with --help", () => {
    vi.spyOn(process.stdout, "write").mockImplementation(() => true);

    const code = run(["--help"]);

    expect(code).toBe(0);

    vi.restoreAllMocks();
  });
});
