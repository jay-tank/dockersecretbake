import { describe, expect, it } from "vitest";
import { checkDocs } from "../src/checkDocs.js";

describe("checkDocs", () => {
  const pkg = { scripts: { build: "tsup", test: "vitest run" } };

  it("runs only the npm-script rule by default", () => {
    const docs = "`npm run deploy` and `LEGACY_VAR` are mentioned here.";

    const violations = checkDocs(docs, pkg);

    expect(violations).toHaveLength(1);
    expect(violations[0].rule).toBe("stale-npm-script");
  });

  it("also runs the env-var rule when validEnvVars is supplied", () => {
    const docs = "`npm run deploy` and `LEGACY_VAR` are mentioned here.";

    const violations = checkDocs(docs, pkg, { validEnvVars: ["DATABASE_URL"] });

    expect(violations).toHaveLength(2);
    expect(violations.map((v) => v.rule).sort()).toEqual([
      "stale-env-var",
      "stale-npm-script",
    ]);
  });

  it("returns violations sorted by line number", () => {
    const docsWithLines = "line1\n`npm run deploy`\nline3\n`npm run publish`";

    const violations = checkDocs(docsWithLines, pkg);

    expect(violations.map((v) => v.line)).toEqual([2, 4]);
  });

  it("returns an empty array for clean docs", () => {
    const docs = "`npm run build` and `npm run test` both work.";

    expect(checkDocs(docs, pkg)).toHaveLength(0);
  });
});
