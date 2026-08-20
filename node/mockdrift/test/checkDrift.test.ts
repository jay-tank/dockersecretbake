import { describe, expect, it } from "vitest";
import { checkDrift } from "../src/checkDrift.js";

describe("checkDrift", () => {
  it("reports no findings when mock exactly matches real shape", () => {
    const real = {
      getUser: (id: string) => id,
      DEFAULT_TIMEOUT: 5000,
    };
    const mock = {
      getUser: (id: string) => id,
      DEFAULT_TIMEOUT: 3000,
    };
    expect(checkDrift(real, mock)).toEqual([]);
  });

  it("flags a real export missing from the mock", () => {
    const real = { getUser: (id: string) => id, deleteUser: (id: string) => id };
    const mock = { getUser: (id: string) => id };
    const findings = checkDrift(real, mock);
    expect(findings).toHaveLength(1);
    expect(findings[0]).toMatchObject({
      kind: "missing-export",
      exportName: "deleteUser",
    });
  });

  it("flags a mock export that no longer exists on the real module (stale)", () => {
    const real = { getUser: (id: string) => id };
    const mock = { getUser: (id: string) => id, legacyFetchUser: (id: string) => id };
    const findings = checkDrift(real, mock);
    expect(findings).toHaveLength(1);
    expect(findings[0]).toMatchObject({
      kind: "stale-export",
      exportName: "legacyFetchUser",
    });
  });

  it("flags a type mismatch when real becomes a function but mock stayed a value", () => {
    const real = { config: () => ({ retries: 3 }) };
    const mock = { config: { retries: 3 } };
    const findings = checkDrift(real, mock);
    expect(findings).toHaveLength(1);
    expect(findings[0]).toMatchObject({
      kind: "type-mismatch",
      exportName: "config",
      realType: "function",
      mockType: "object",
    });
  });

  it("flags an arity mismatch when the mock expects MORE parameters than the real function now takes", () => {
    const real = { charge: (amount: number) => amount };
    const mock = { charge: (amount: number, currency: string) => amount };
    const findings = checkDrift(real, mock);
    expect(findings).toHaveLength(1);
    expect(findings[0]).toMatchObject({
      kind: "arity-mismatch",
      exportName: "charge",
      realArity: 1,
      mockArity: 2,
    });
  });

  it("flags a wider mock even when real is narrower (the general widening case)", () => {
    const real = { charge: (amount: number) => amount };
    const mock = { charge: (amount: number, currency: string) => amount };
    const findings = checkDrift(real, mock);
    expect(findings).toHaveLength(1);
    expect(findings[0].kind).toBe("arity-mismatch");
  });

  it("allows a mock with fewer parameters than the real function (subset stub) by default", () => {
    const real = { charge: (amount: number, currency: string, meta: object) => amount };
    const mock = { charge: (amount: number) => amount };
    expect(checkDrift(real, mock)).toEqual([]);
  });

  it("requires exact arity when allowNarrowerArity is false", () => {
    const real = { charge: (amount: number, currency: string) => amount };
    const mock = { charge: (amount: number) => amount };
    const findings = checkDrift(real, mock, { allowNarrowerArity: false });
    expect(findings).toHaveLength(1);
    expect(findings[0].kind).toBe("arity-mismatch");
  });

  it("respects the ignore list for both missing and stale exports", () => {
    const real = { getUser: (id: string) => id, internalHelper: () => 1 };
    const mock = { getUser: (id: string) => id, legacyStub: () => 1 };
    const findings = checkDrift(real, mock, {
      ignore: ["internalHelper", "legacyStub"],
    });
    expect(findings).toEqual([]);
  });

  it("does not false-positive on unrelated exports with matching shapes (avoids noise)", () => {
    const real = {
      getUser: (id: string) => id,
      listUsers: () => [],
      UserRole: { ADMIN: "admin", MEMBER: "member" },
    };
    const mock = {
      getUser: (id: string) => id,
      listUsers: () => [],
      UserRole: { ADMIN: "admin", MEMBER: "member" },
    };
    expect(checkDrift(real, mock)).toEqual([]);
  });

  it("handles a fully empty pair without throwing", () => {
    expect(checkDrift({}, {})).toEqual([]);
  });
});
