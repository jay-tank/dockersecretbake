import { describe, expect, it } from "vitest";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { loadDenyList } from "../src/denylist.js";

const __dirname = dirname(fileURLToPath(import.meta.url));
const fixturesDir = join(__dirname, "..", "examples", "fixtures");

describe("loadDenyList", () => {
  it("parses package names, skipping blank lines and comments", () => {
    const list = loadDenyList(join(fixturesDir, "deny-list.txt"));
    expect(list).toEqual(["denylisted-pkg"]);
  });
});
