import { describe, expect, it } from "vitest";
import { checkCoverage } from "../src/checkCoverage.js";
import { APPSTORE_CRITICAL_TYPES, PLAY_CRITICAL_TYPES } from "../src/tables.js";

describe("checkCoverage — appstore", () => {
  it("reports no gaps when all critical types and subtypes are fully covered", () => {
    const handledTypes = Object.keys(APPSTORE_CRITICAL_TYPES);
    const handledSubtypes: Record<string, string[]> = {};
    for (const [type, subtypes] of Object.entries(APPSTORE_CRITICAL_TYPES)) {
      if (subtypes.length > 0) {
        handledSubtypes[type] = [...subtypes];
      }
    }

    const gaps = checkCoverage({ platform: "appstore", handledTypes, handledSubtypes });

    expect(gaps).toHaveLength(0);
  });

  it("flags a missing critical type as EG001", () => {
    const handledTypes = Object.keys(APPSTORE_CRITICAL_TYPES).filter(
      (t) => t !== "REFUND",
    );

    const gaps = checkCoverage({ platform: "appstore", handledTypes });

    expect(gaps).toContainEqual(
      expect.objectContaining({
        code: "EG001",
        platform: "appstore",
        notificationType: "REFUND",
      }),
    );
  });

  it("flags a type handled without subtype distinction as EG002", () => {
    const handledTypes = Object.keys(APPSTORE_CRITICAL_TYPES);
    // DID_FAIL_TO_RENEW is handled at the type level, but no subtypes declared.
    const handledSubtypes = { DID_FAIL_TO_RENEW: [] };

    const gaps = checkCoverage({ platform: "appstore", handledTypes, handledSubtypes });

    expect(gaps).toContainEqual(
      expect.objectContaining({
        code: "EG002",
        platform: "appstore",
        notificationType: "DID_FAIL_TO_RENEW",
      }),
    );
    // Should not also fire EG001 for the same type since it IS in handledTypes.
    expect(
      gaps.filter((g) => g.notificationType === "DID_FAIL_TO_RENEW" && g.code === "EG001"),
    ).toHaveLength(0);
  });

  it("does not flag EG002 for a type with no documented subtypes", () => {
    const handledTypes = Object.keys(APPSTORE_CRITICAL_TYPES);

    const gaps = checkCoverage({ platform: "appstore", handledTypes, handledSubtypes: {} });

    // REFUND, GRACE_PERIOD_EXPIRED, REVOKE, CONSUMPTION_REQUEST, REFUND_REVERSED
    // have no documented subtypes and must never produce EG002.
    for (const type of ["REFUND", "GRACE_PERIOD_EXPIRED", "REVOKE", "CONSUMPTION_REQUEST", "REFUND_REVERSED"]) {
      expect(gaps.filter((g) => g.notificationType === type)).toHaveLength(0);
    }
  });
});

describe("checkCoverage — play", () => {
  it("reports no gaps when all critical Play types are covered", () => {
    const handledTypes = Object.keys(PLAY_CRITICAL_TYPES);

    const gaps = checkCoverage({ platform: "play", handledTypes });

    expect(gaps).toHaveLength(0);
  });

  it("flags a missing critical Play type as EG001", () => {
    const handledTypes = Object.keys(PLAY_CRITICAL_TYPES).filter(
      (t) => t !== "SUBSCRIPTION_REVOKED",
    );

    const gaps = checkCoverage({ platform: "play", handledTypes });

    expect(gaps).toContainEqual(
      expect.objectContaining({
        code: "EG001",
        platform: "play",
        notificationType: "SUBSCRIPTION_REVOKED",
      }),
    );
  });

  it("never produces EG002 for Play, since Play has no documented subtypes", () => {
    const handledTypes = Object.keys(PLAY_CRITICAL_TYPES);

    const gaps = checkCoverage({ platform: "play", handledTypes, handledSubtypes: {} });

    expect(gaps.filter((g) => g.code === "EG002")).toHaveLength(0);
  });
});

describe("checkCoverage — platform-mismatch sanity check", () => {
  it("does not credit Play type names toward App Store coverage", () => {
    const gaps = checkCoverage({
      platform: "appstore",
      handledTypes: Object.keys(PLAY_CRITICAL_TYPES), // wrong platform's names
    });

    // Every App Store critical type should still be reported missing.
    const missingTypes = gaps.filter((g) => g.code === "EG001").map((g) => g.notificationType);
    expect(missingTypes.sort()).toEqual(Object.keys(APPSTORE_CRITICAL_TYPES).sort());
  });

  it("does not credit App Store type names toward Play coverage", () => {
    const gaps = checkCoverage({
      platform: "play",
      handledTypes: Object.keys(APPSTORE_CRITICAL_TYPES), // wrong platform's names
    });

    const missingTypes = gaps.filter((g) => g.code === "EG001").map((g) => g.notificationType);
    expect(missingTypes.sort()).toEqual(Object.keys(PLAY_CRITICAL_TYPES).sort());
  });
});
