import { describe, expect, it } from "vitest";
import { buildMarkdown, noteForChange, summarize } from "../src/prose.js";
import type { FieldChange } from "../src/types.js";

describe("noteForChange", () => {
  it("describes a removed required field", () => {
    const change: FieldChange = {
      kind: "field-removed",
      field: "timeout",
      before: { type: "number", required: true },
      breaking: true,
    };
    const note = noteForChange(change);
    expect(note).toContain("`timeout`");
    expect(note).toContain("removed");
  });

  it("describes a breaking added field", () => {
    const change: FieldChange = {
      kind: "field-added",
      field: "apiKey",
      after: { type: "string", required: true },
      breaking: true,
    };
    const note = noteForChange(change);
    expect(note).toContain("required");
    expect(note).toContain("apiKey");
  });

  it("describes a non-breaking added field with default", () => {
    const change: FieldChange = {
      kind: "field-added",
      field: "retries",
      after: { type: "number", required: true, default: 3 },
      breaking: false,
    };
    const note = noteForChange(change);
    expect(note).toContain("defaults to 3");
  });

  it("describes a type change", () => {
    const change: FieldChange = {
      kind: "type-changed",
      field: "timeout",
      before: { type: "number" },
      after: { type: "string" },
      breaking: true,
    };
    const note = noteForChange(change);
    expect(note).toContain("`number`");
    expect(note).toContain("`string`");
  });

  it("describes a default change with old and new values", () => {
    const change: FieldChange = {
      kind: "default-changed",
      field: "timeout",
      before: { type: "number", default: 30 },
      after: { type: "number", default: 60 },
      breaking: false,
    };
    const note = noteForChange(change);
    expect(note).toContain("30");
    expect(note).toContain("60");
  });
});

describe("summarize", () => {
  it("reports no changes", () => {
    expect(summarize([])).toMatch(/no structural changes/i);
  });

  it("counts changes and flags breaking ones", () => {
    const changes: FieldChange[] = [
      { kind: "field-removed", field: "a", breaking: true },
      { kind: "field-added", field: "b", breaking: false },
    ];
    const summary = summarize(changes);
    expect(summary).toContain("2 changes");
    expect(summary).toContain("`a`");
  });
});

describe("buildMarkdown", () => {
  it("joins summary and numbered notes", () => {
    const md = buildMarkdown("summary here", ["note one", "note two"]);
    expect(md).toContain("summary here");
    expect(md).toContain("1. note one");
    expect(md).toContain("2. note two");
  });
});
