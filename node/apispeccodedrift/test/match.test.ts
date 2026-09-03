import { describe, expect, it } from "vitest";
import { globToRegExp, matchesAnyGlob } from "../src/match.js";

describe("globToRegExp", () => {
  it("matches a literal path exactly", () => {
    expect(globToRegExp("/internal/debug").test("/internal/debug")).toBe(true);
    expect(globToRegExp("/internal/debug").test("/internal/debug2")).toBe(false);
  });

  it("matches * as any run of characters", () => {
    const re = globToRegExp("/internal/*");
    expect(re.test("/internal/debug")).toBe(true);
    expect(re.test("/internal/health/deep")).toBe(true);
    expect(re.test("/public/debug")).toBe(false);
  });

  it("matches ? as exactly one character", () => {
    const re = globToRegExp("/v?/users");
    expect(re.test("/v1/users")).toBe(true);
    expect(re.test("/v12/users")).toBe(false);
  });

  it("escapes regex special characters in the literal portion", () => {
    const re = globToRegExp("/users.json");
    expect(re.test("/users.json")).toBe(true);
    expect(re.test("/usersXjson")).toBe(false);
  });
});

describe("matchesAnyGlob", () => {
  it("returns true if any glob matches", () => {
    expect(matchesAnyGlob("/internal/debug", ["/other/*", "/internal/*"])).toBe(true);
  });

  it("returns false if no glob matches", () => {
    expect(matchesAnyGlob("/users", ["/internal/*"])).toBe(false);
  });

  it("returns false for an empty glob list", () => {
    expect(matchesAnyGlob("/users", [])).toBe(false);
  });
});
