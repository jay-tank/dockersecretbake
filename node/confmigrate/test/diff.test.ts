import { describe, expect, it } from "vitest";
import { diffSchemas } from "../src/diff.js";
import type { ConfigSchema } from "../src/types.js";

describe("diffSchemas", () => {
  it("detects a removed field", () => {
    const before: ConfigSchema = { timeout: { type: "number", required: true } };
    const after: ConfigSchema = {};
    const changes = diffSchemas(before, after);
    expect(changes).toEqual([
      { kind: "field-removed", field: "timeout", before: before.timeout, breaking: true },
    ]);
  });

  it("marks a removed optional field as non-breaking", () => {
    const before: ConfigSchema = { nickname: { type: "string", required: false } };
    const after: ConfigSchema = {};
    const changes = diffSchemas(before, after);
    expect(changes[0].breaking).toBe(false);
  });

  it("detects an added field with no default, required as breaking", () => {
    const before: ConfigSchema = {};
    const after: ConfigSchema = { apiKey: { type: "string", required: true } };
    const changes = diffSchemas(before, after);
    expect(changes).toEqual([
      { kind: "field-added", field: "apiKey", after: after.apiKey, breaking: true },
    ]);
  });

  it("detects an added field with a default as non-breaking", () => {
    const before: ConfigSchema = {};
    const after: ConfigSchema = { retries: { type: "number", required: true, default: 3 } };
    const changes = diffSchemas(before, after);
    expect(changes[0].breaking).toBe(false);
  });

  it("detects an added optional field as non-breaking", () => {
    const before: ConfigSchema = {};
    const after: ConfigSchema = { label: { type: "string", required: false } };
    const changes = diffSchemas(before, after);
    expect(changes[0].breaking).toBe(false);
  });

  it("detects a type change as breaking", () => {
    const before: ConfigSchema = { timeout: { type: "number" } };
    const after: ConfigSchema = { timeout: { type: "string" } };
    const changes = diffSchemas(before, after);
    expect(changes).toEqual([
      {
        kind: "type-changed",
        field: "timeout",
        before: before.timeout,
        after: after.timeout,
        breaking: true,
      },
    ]);
  });

  it("detects a required-changed from optional to required with no default as breaking", () => {
    const before: ConfigSchema = { region: { type: "string", required: false } };
    const after: ConfigSchema = { region: { type: "string", required: true } };
    const changes = diffSchemas(before, after);
    expect(changes).toEqual([
      {
        kind: "required-changed",
        field: "region",
        before: before.region,
        after: after.region,
        breaking: true,
      },
    ]);
  });

  it("detects a required-changed from optional to required with default as non-breaking", () => {
    const before: ConfigSchema = { region: { type: "string", required: false } };
    const after: ConfigSchema = { region: { type: "string", required: true, default: "us-east-1" } };
    const changes = diffSchemas(before, after);
    expect(changes[0].breaking).toBe(false);
  });

  it("detects a required-changed from required to optional as non-breaking", () => {
    const before: ConfigSchema = { region: { type: "string", required: true } };
    const after: ConfigSchema = { region: { type: "string", required: false } };
    const changes = diffSchemas(before, after);
    expect(changes).toEqual([
      {
        kind: "required-changed",
        field: "region",
        before: before.region,
        after: after.region,
        breaking: false,
      },
    ]);
  });

  it("detects a default-changed as non-breaking", () => {
    const before: ConfigSchema = { timeout: { type: "number", default: 30 } };
    const after: ConfigSchema = { timeout: { type: "number", default: 60 } };
    const changes = diffSchemas(before, after);
    expect(changes).toEqual([
      {
        kind: "default-changed",
        field: "timeout",
        before: before.timeout,
        after: after.timeout,
        breaking: false,
      },
    ]);
  });

  it("returns no changes for identical schemas", () => {
    const schema: ConfigSchema = { timeout: { type: "number", required: true, default: 30 } };
    expect(diffSchemas(schema, { ...schema })).toEqual([]);
  });

  it("detects a rename as one removal and one addition, without inferring equivalence", () => {
    const before: ConfigSchema = { timeout: { type: "number" } };
    const after: ConfigSchema = { timeoutMs: { type: "number" } };
    const changes = diffSchemas(before, after);
    expect(changes.map((c) => c.kind).sort()).toEqual(["field-added", "field-removed"]);
  });

  it("can produce multiple changes for the same field", () => {
    const before: ConfigSchema = { timeout: { type: "number", required: false } };
    const after: ConfigSchema = { timeout: { type: "string", required: true, default: "30s" } };
    const changes = diffSchemas(before, after);
    const kinds = changes.map((c) => c.kind).sort();
    expect(kinds).toEqual(["default-changed", "required-changed", "type-changed"]);
  });
});
