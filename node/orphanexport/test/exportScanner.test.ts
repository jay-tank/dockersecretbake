import { describe, expect, it } from "vitest";
import { Project } from "ts-morph";
import { scanEntryPointExports } from "../src/exportScanner.js";
import { writeFileSync, mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

function writeTempEntry(source: string): string {
  const dir = mkdtempSync(join(tmpdir(), "orphanexport-test-"));
  const file = join(dir, "index.ts");
  writeFileSync(file, source, "utf8");
  return file;
}

describe("scanEntryPointExports", () => {
  it("finds exported function, class, interface, type alias, enum, and const", () => {
    const file = writeTempEntry(`
export function doThing(): void {}
export class Widget {}
export interface Options {}
export type Result = string;
export enum Color { Red, Blue }
export const VERSION = "1.0.0";
`);
    const symbols = scanEntryPointExports(file);
    const byName = Object.fromEntries(symbols.map((s) => [s.name, s]));

    expect(byName.doThing.kind).toBe("function");
    expect(byName.Widget.kind).toBe("class");
    expect(byName.Options.kind).toBe("interface");
    expect(byName.Result.kind).toBe("type");
    expect(byName.Color.kind).toBe("enum");
    expect(byName.VERSION.kind).toBe("const");
    expect(symbols).toHaveLength(6);
  });

  it("finds let/var exports with correct kind", () => {
    const file = writeTempEntry(`
export let counter = 0;
export var legacyFlag = false;
`);
    const symbols = scanEntryPointExports(file);
    const byName = Object.fromEntries(symbols.map((s) => [s.name, s]));
    expect(byName.counter.kind).toBe("let");
    expect(byName.legacyFlag.kind).toBe("var");
  });

  it("handles export { a, b } re-export lists", () => {
    const file = writeTempEntry(`
function internalA(): void {}
const internalB = 42;
export { internalA, internalB };
`);
    const symbols = scanEntryPointExports(file);
    const names = symbols.map((s) => s.name).sort();
    expect(names).toEqual(["internalA", "internalB"]);
  });

  it("records a named default export by its declared identifier", () => {
    const file = writeTempEntry(`
export default function myThing(): void {}
`);
    const symbols = scanEntryPointExports(file);
    expect(symbols).toHaveLength(1);
    expect(symbols[0].name).toBe("myThing");
    expect(symbols[0].isDefault).toBe(true);
  });

  it("falls back to the literal name 'default' for an anonymous default export", () => {
    const file = writeTempEntry(`
export default class {}
`);
    const symbols = scanEntryPointExports(file);
    expect(symbols).toHaveLength(1);
    expect(symbols[0].name).toBe("default");
    expect(symbols[0].isDefault).toBe(true);
  });

  it("reports 1-based line numbers matching the declaration location", () => {
    const file = writeTempEntry(`export const A = 1;
export const B = 2;
export const C = 3;
`);
    const symbols = scanEntryPointExports(file);
    const byName = Object.fromEntries(symbols.map((s) => [s.name, s]));
    expect(byName.A.line).toBe(1);
    expect(byName.B.line).toBe(2);
    expect(byName.C.line).toBe(3);
  });

  it("does not include declarations that are not exported", () => {
    const file = writeTempEntry(`
export function pub(): void {}
function priv(): void {}
`);
    const symbols = scanEntryPointExports(file);
    expect(symbols.map((s) => s.name)).toEqual(["pub"]);
  });
});

describe("Project sanity check (ts-morph integration assumption)", () => {
  it("exposes getExportedDeclarations on an in-memory project", () => {
    const project = new Project({ useInMemoryFileSystem: true });
    const sf = project.createSourceFile("virtual.ts", "export const x = 1;");
    expect(sf.getExportedDeclarations().has("x")).toBe(true);
  });
});
