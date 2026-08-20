import { describe, it, expect } from "vitest";
import { findModuleScopeSingletonPatterns } from "../src/singletonPatterns.js";

describe("findModuleScopeSingletonPatterns", () => {
  it("detects module-scope new Map()", () => {
    const src = `const cache = new Map();\nexport function get(k) { return cache.get(k); }`;
    const matches = findModuleScopeSingletonPatterns(src);
    expect(matches.some((m) => m.pattern.includes("new Map"))).toBe(true);
  });

  it("detects bare Symbol() but not Symbol.for()", () => {
    const bare = `const tag = Symbol("widget");`;
    const forCall = `const tag = Symbol.for("widget");`;
    expect(findModuleScopeSingletonPatterns(bare).length).toBeGreaterThan(0);
    expect(findModuleScopeSingletonPatterns(forCall).length).toBe(0);
  });

  it("ignores state created inside function bodies", () => {
    const src = `function make() {\n  const local = new Map();\n  return local;\n}`;
    const matches = findModuleScopeSingletonPatterns(src);
    expect(matches.length).toBe(0);
  });

  it("returns no matches for plain function exports", () => {
    const src = `export function add(a, b) {\n  return a + b;\n}`;
    expect(findModuleScopeSingletonPatterns(src).length).toBe(0);
  });
});
