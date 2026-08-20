import { criticalTypesFor, type Platform } from "./tables.js";

export interface CheckCoverageInput {
  /** Which platform's notification matrix to check against. */
  platform: Platform;
  /** notificationType values the caller's handler covers. */
  handledTypes: string[];
  /**
   * For a type that carries documented subtypes, the subtype values the
   * caller's handler distinguishes. An entry with an empty array
   * declares "this type is handled, but no subtype is distinguished"
   * (which is exactly what triggers EG002 if the type has critical
   * subtypes).
   */
  handledSubtypes?: Record<string, string[]>;
}

export interface Gap {
  code: "EG001" | "EG002";
  platform: Platform;
  notificationType: string;
  subtype?: string;
  message: string;
}

/**
 * Compares a caller-declared notification-handler coverage list against
 * the built-in critical type/subtype table for the given platform and
 * returns the gaps found.
 *
 * - EG001 (blocker): a critical notificationType is entirely absent from
 *   `handledTypes`.
 * - EG002 (warn): a critical notificationType with documented subtypes is
 *   present in `handledTypes`, but `handledSubtypes` doesn't distinguish
 *   any of its critical subtypes for that type.
 *
 * Returns an empty array when coverage is complete. Never throws on
 * unrecognized entries in `handledTypes`/`handledSubtypes` — those are
 * simply not matched against the table (this is a coverage check, not a
 * schema validator).
 */
export function checkCoverage(input: CheckCoverageInput): Gap[] {
  const { platform, handledTypes, handledSubtypes = {} } = input;
  const table = criticalTypesFor(platform);
  const handledSet = new Set(handledTypes);
  const gaps: Gap[] = [];

  for (const [notificationType, criticalSubtypes] of Object.entries(table)) {
    if (!handledSet.has(notificationType)) {
      gaps.push({
        code: "EG001",
        platform,
        notificationType,
        message: `Critical ${platform === "appstore" ? "App Store" : "Google Play"} notification type "${notificationType}" is not present in handledTypes.`,
      });
      continue;
    }

    if (criticalSubtypes.length === 0) {
      continue;
    }

    const declaredSubtypes = handledSubtypes[notificationType];
    const distinguishesAny =
      Array.isArray(declaredSubtypes) &&
      declaredSubtypes.some((s) => criticalSubtypes.includes(s));

    if (!distinguishesAny) {
      gaps.push({
        code: "EG002",
        platform,
        notificationType,
        subtype: criticalSubtypes.join("|"),
        message: `Notification type "${notificationType}" is handled, but its documented subtypes (${criticalSubtypes.join(", ")}) are not distinguished in handledSubtypes.`,
      });
    }
  }

  return gaps;
}
