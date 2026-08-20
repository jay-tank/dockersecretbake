import { describe, expect, it } from "vitest";
import { checkStaleNpmScripts } from "../src/rules/staleNpmScripts.js";

const pkg = { scripts: { build: "tsup", test: "vitest run", lint: "eslint ." } };

describe("checkStaleNpmScripts", () => {
  it("flags a script referenced in a fenced code block that no longer exists", () => {
    const docs = [
      "# my-project",
      "",
      "```bash",
      "npm run deploy",
      "```",
    ].join("\n");

    const violations = checkStaleNpmScripts(docs, pkg);

    expect(violations).toHaveLength(1);
    expect(violations[0]).toMatchObject({
      rule: "stale-npm-script",
      reference: "deploy",
      line: 4,
    });
  });

  it("flags a script referenced in inline code", () => {
    const docs = "Run `npm run publish-package` to ship it.";

    const violations = checkStaleNpmScripts(docs, pkg);

    expect(violations).toHaveLength(1);
    expect(violations[0].reference).toBe("publish-package");
  });

  it("does not flag scripts that exist in package.json", () => {
    const docs = [
      "```bash",
      "npm run build",
      "npm run test",
      "npm run lint",
      "```",
    ].join("\n");

    expect(checkStaleNpmScripts(docs, pkg)).toHaveLength(0);
  });

  it("supports npm run-script alias form", () => {
    const docs = "`npm run-script build`";

    expect(checkStaleNpmScripts(docs, pkg)).toHaveLength(0);
  });

  it("respects extraValidScripts for scripts not literally in package.json (e.g. npx-provided)", () => {
    const docs = "`npm run release`";

    expect(
      checkStaleNpmScripts(docs, pkg, { extraValidScripts: ["release"] }),
    ).toHaveLength(0);
  });

  it("dedupes repeated references to the same stale script", () => {
    const docs = [
      "Run `npm run deploy` once.",
      "Then run `npm run deploy` again.",
    ].join("\n");

    expect(checkStaleNpmScripts(docs, pkg)).toHaveLength(1);
  });

  // --- false-positive avoidance ---

  it("does not flag prose mentioning 'npm run' without code formatting", () => {
    const docs =
      "You can npm run any script you like as part of your workflow, whatever suits your project.";

    expect(checkStaleNpmScripts(docs, pkg)).toHaveLength(0);
  });

  it("does not flag a placeholder in angle brackets", () => {
    const docs = "`npm run <script-name>`";

    expect(checkStaleNpmScripts(docs, pkg)).toHaveLength(0);
  });

  it("does not flag a placeholder referencing a shell variable", () => {
    const docs = "`npm run $SCRIPT_NAME`";

    expect(checkStaleNpmScripts(docs, pkg)).toHaveLength(0);
  });

  it("ignores trailing flags/args after the script name", () => {
    const docs = "`npm run test -- --coverage`";

    expect(checkStaleNpmScripts(docs, pkg)).toHaveLength(0);
  });

  it("handles an empty scripts block without throwing", () => {
    const docs = "`npm run build`";

    const violations = checkStaleNpmScripts(docs, {});

    expect(violations).toHaveLength(1);
    expect(violations[0].reference).toBe("build");
  });

  it("returns no violations for docs with no npm run references", () => {
    const docs = "# Project\n\nJust a plain README with no scripts mentioned.";

    expect(checkStaleNpmScripts(docs, pkg)).toHaveLength(0);
  });
});
