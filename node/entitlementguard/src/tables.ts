/**
 * Built-in critical notification type/subtype tables for both platforms.
 *
 * This module is the actual differentiator of the package: it encodes,
 * in one place, the subset of Apple's App Store Server Notifications V2
 * and Google Play's Real-time Developer Notifications (RTDN) matrix that
 * matters for entitlement sync — instead of leaving every integrator to
 * re-derive it from Apple/Google docs and forum threads.
 *
 * Sources (see DETAILS.md for the full research trail):
 * - Apple, `notificationType` enum:
 *   https://developer.apple.com/documentation/appstoreservernotifications/notificationtype
 * - Apple, `subtype` enum:
 *   https://developer.apple.com/documentation/appstoreservernotifications/subtype
 * - Google Play, RTDN reference (`SubscriptionNotification.notificationType`):
 *   https://developer.android.com/google/play/billing/rtdn-reference
 */

export type Platform = "appstore" | "play";

/**
 * Apple App Store Server Notifications V2 — critical notificationType
 * values for entitlement sync, and which of them carry a documented
 * subtype worth distinguishing.
 *
 * "Critical" here means: missing this type in a handler will directly
 * cause an entitlement to go stale (a renewal, expiry, refund, or
 * revocation is not reflected) or a compliance-relevant state (a price
 * increase consent) is not tracked. Types omitted deliberately (e.g.
 * `TEST`, `EXTERNAL_PURCHASE_TOKEN`, `METADATA_UPDATE`, `MIGRATION`,
 * `PRICE_CHANGE`, `RESCIND_CONSENT`, `ONE_TIME_CHARGE`,
 * `RENEWAL_EXTENDED`) either carry no entitlement-state implication or
 * apply only to non-subscription / Advanced-Commerce-API flows outside
 * this package's scope. See DETAILS.md for the full type-by-type
 * rationale.
 */
export const APPSTORE_CRITICAL_TYPES: Record<string, string[]> = {
  // Subscription successfully renewed (normal renewal or recovery from a
  // prior billing failure). Subtype BILLING_RECOVERY distinguishes "back
  // from the dead" renewals from ordinary ones.
  DID_RENEW: ["BILLING_RECOVERY"],

  // Subscription expired. Subtype distinguishes *why* it expired
  // (voluntary cancel, exhausted billing retries, unaccepted price
  // increase, product pulled from sale) — each implies different
  // downstream handling (e.g. win-back offers vs. compliance follow-up).
  EXPIRED: ["VOLUNTARY", "BILLING_RETRY", "PRICE_INCREASE", "PRODUCT_NOT_FOR_SALE"],

  // Subscription failed to renew and entered the billing-retry / grace
  // period. Subtype GRACE_PERIOD means the app should keep granting
  // access during the grace window — a materially different entitlement
  // decision than an ordinary renewal failure.
  DID_FAIL_TO_RENEW: ["GRACE_PERIOD"],

  // The billing grace period ended without a successful renewal —
  // entitlement must now be revoked. No documented subtype.
  GRACE_PERIOD_EXPIRED: [],

  // App Store refunded a transaction — entitlement must be revoked
  // (or the consumable/credit clawed back). No documented subtype.
  REFUND: [],

  // A previously granted refund was reversed after a dispute —
  // entitlement should be restored. No documented subtype.
  REFUND_REVERSED: [],

  // Customer was informed of / responded to a price increase. Subtype
  // distinguishes "notified, no response yet" (PENDING) from "consented"
  // (ACCEPTED) — a compliance-relevant distinction (Apple requires
  // consent tracking for certain price increases).
  PRICE_INCREASE: ["PENDING", "ACCEPTED"],

  // New subscription purchase. Subtype distinguishes a true first-time
  // purchase from a resubscribe to a previously-lapsed subscription,
  // which matters for win-back / lifecycle analytics and re-provisioning
  // logic that differs from a first activation.
  SUBSCRIBED: ["INITIAL_BUY", "RESUBSCRIBE"],

  // Customer changed auto-renewal on/off. Subtype tells you which
  // direction — needed to know whether to expect an upcoming expiry.
  DID_CHANGE_RENEWAL_STATUS: ["AUTO_RENEW_ENABLED", "AUTO_RENEW_DISABLED"],

  // Customer changed their subscription plan (upgrade/downgrade) or
  // canceled a pending downgrade, effective at next renewal. Subtype
  // tells you the direction of the plan change.
  DID_CHANGE_RENEWAL_PREF: ["UPGRADE", "DOWNGRADE"],

  // An In-App Purchase made available through Family Sharing is no
  // longer available to the family member — entitlement must be
  // revoked for that user. No documented subtype.
  REVOKE: [],

  // Customer redeemed a subscription offer or offer code. Subtype
  // distinguishes first-time buy / resubscribe / upgrade / downgrade —
  // each implying different entitlement/provisioning handling.
  OFFER_REDEEMED: ["INITIAL_BUY", "RESUBSCRIBE", "UPGRADE", "DOWNGRADE"],

  // Customer initiated a refund request for a consumable or
  // auto-renewable subscription; App Store is requesting consumption
  // data from the app. No documented subtype.
  CONSUMPTION_REQUEST: [],
};

/**
 * Full set of Apple subtype values that are documented as applying to
 * some notificationType, for reference / sanity-checking caller input.
 * Not all of these appear in APPSTORE_CRITICAL_TYPES above (e.g.
 * EXTERNAL_PURCHASE_TOKEN's CREATED/ACTIVE_TOKEN_REMINDER/UNREPORTED,
 * and RENEWAL_EXTENSION's SUMMARY/FAILURE, belong to types this package
 * treats as out of scope).
 */
export const APPSTORE_KNOWN_SUBTYPES = new Set([
  "INITIAL_BUY",
  "RESUBSCRIBE",
  "DOWNGRADE",
  "UPGRADE",
  "AUTO_RENEW_ENABLED",
  "AUTO_RENEW_DISABLED",
  "VOLUNTARY",
  "BILLING_RETRY",
  "PRICE_INCREASE",
  "PRODUCT_NOT_FOR_SALE",
  "GRACE_PERIOD",
  "BILLING_RECOVERY",
  "PENDING",
  "ACCEPTED",
  "SUMMARY",
  "FAILURE",
  "CREATED",
  "ACTIVE_TOKEN_REMINDER",
  "UNREPORTED",
]);

/**
 * Google Play RTDN — critical `SubscriptionNotification.notificationType`
 * values for entitlement sync, keyed by the symbolic name (see comment
 * for the numeric code Google actually sends on the wire).
 *
 * Google Play does not document meaningful subtypes for these
 * notifications the way Apple does (RTDN carries no subtype field at
 * all) — every entry maps to an empty subtype array, and EG002 never
 * fires for `platform: "play"`. See DETAILS.md.
 */
export const PLAY_CRITICAL_TYPES: Record<string, string[]> = {
  SUBSCRIPTION_RECOVERED: [], // code 1 — recovered from account hold
  SUBSCRIPTION_RENEWED: [], // code 2
  SUBSCRIPTION_CANCELED: [], // code 3 — voluntary or involuntary cancel
  SUBSCRIPTION_PURCHASED: [], // code 4
  SUBSCRIPTION_ON_HOLD: [], // code 5 — entered account hold
  SUBSCRIPTION_IN_GRACE_PERIOD: [], // code 6
  SUBSCRIPTION_RESTARTED: [], // code 7 — restored via Play > Account
  SUBSCRIPTION_DEFERRED: [], // code 9 — recurrence time extended
  SUBSCRIPTION_PAUSED: [], // code 10
  SUBSCRIPTION_PAUSE_SCHEDULE_CHANGED: [], // code 11
  SUBSCRIPTION_REVOKED: [], // code 12 — revoked before expiration
  SUBSCRIPTION_EXPIRED: [], // code 13
  // Note: SUBSCRIPTION_PRICE_CHANGE_CONFIRMED (code 8) is documented by
  // Google as deprecated and is intentionally excluded from the
  // critical-type table; SUBSCRIPTION_PRICE_CHANGE_UPDATED (code 19) is
  // its non-deprecated replacement path and also excluded here as it
  // does not by itself change entitlement state the way the above do.
};

export function criticalTypesFor(platform: Platform): Record<string, string[]> {
  return platform === "appstore" ? APPSTORE_CRITICAL_TYPES : PLAY_CRITICAL_TYPES;
}
