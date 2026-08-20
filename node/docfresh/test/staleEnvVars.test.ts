import { describe, expect, it } from "vitest";
import { checkStaleEnvVars } from "../src/rules/staleEnvVars.js";

const validEnvVars = ["DATABASE_URL", "API_KEY"];

describe("checkStaleEnvVars", () => {
  it("flags an env var not in the valid set", () => {
    const docs = "```bash\nexport LEGACY_TOKEN=xyz\n```";

    const violations = checkStaleEnvVars(docs, { validEnvVars });

    expect(violations).toHaveLength(1);
    expect(violations[0]).toMatchObject({
      rule: "stale-env-var",
      reference: "LEGACY_TOKEN",
    });
  });

  it("does not flag env vars that are in the valid set", () => {
    const docs = "`DATABASE_URL` and `API_KEY` are required.";

    expect(checkStaleEnvVars(docs, { validEnvVars })).toHaveLength(0);
  });

  it("does not flag plain acronyms without an underscore", () => {
    const docs = "```bash\ncurl $URL --header JSON\n```";

    expect(checkStaleEnvVars(docs, { validEnvVars })).toHaveLength(0);
  });

  it("does not flag prose outside of code formatting", () => {
    const docs = "Set LEGACY_TOKEN somewhere in your shell profile.";

    expect(checkStaleEnvVars(docs, { validEnvVars })).toHaveLength(0);
  });

  it("dedupes repeated references", () => {
    const docs = "`OLD_SECRET_KEY` is used here and `OLD_SECRET_KEY` again there.";

    expect(checkStaleEnvVars(docs, { validEnvVars })).toHaveLength(1);
  });
});
