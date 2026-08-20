import { checkCoverage } from "../src/index.js";

// --- App Store: a handler with a couple of realistic gaps ---------------

const appStoreHandledTypes = [
  "DID_RENEW",
  "EXPIRED",
  "DID_FAIL_TO_RENEW", // handled at the type level...
  "SUBSCRIBED",
  "DID_CHANGE_RENEWAL_STATUS",
  "DID_CHANGE_RENEWAL_PREF",
  "REVOKE",
  "OFFER_REDEEMED",
  "CONSUMPTION_REQUEST",
  // Missing: GRACE_PERIOD_EXPIRED, REFUND, REFUND_REVERSED, PRICE_INCREASE
];

const appStoreHandledSubtypes = {
  DID_FAIL_TO_RENEW: [], // ...but no subtype distinguished -> EG002
  DID_RENEW: ["BILLING_RECOVERY"],
  SUBSCRIBED: ["INITIAL_BUY", "RESUBSCRIBE"],
  DID_CHANGE_RENEWAL_STATUS: ["AUTO_RENEW_ENABLED", "AUTO_RENEW_DISABLED"],
  DID_CHANGE_RENEWAL_PREF: ["UPGRADE", "DOWNGRADE"],
  OFFER_REDEEMED: ["INITIAL_BUY", "RESUBSCRIBE", "UPGRADE", "DOWNGRADE"],
};

const appStoreGaps = checkCoverage({
  platform: "appstore",
  handledTypes: appStoreHandledTypes,
  handledSubtypes: appStoreHandledSubtypes,
});

console.log("--- App Store gaps ---");
console.log(JSON.stringify(appStoreGaps, null, 2));

// --- Google Play: a fully-covered handler --------------------------------

const playHandledTypes = [
  "SUBSCRIPTION_RECOVERED",
  "SUBSCRIPTION_RENEWED",
  "SUBSCRIPTION_CANCELED",
  "SUBSCRIPTION_PURCHASED",
  "SUBSCRIPTION_ON_HOLD",
  "SUBSCRIPTION_IN_GRACE_PERIOD",
  "SUBSCRIPTION_RESTARTED",
  "SUBSCRIPTION_DEFERRED",
  "SUBSCRIPTION_PAUSED",
  "SUBSCRIPTION_PAUSE_SCHEDULE_CHANGED",
  "SUBSCRIPTION_REVOKED",
  "SUBSCRIPTION_EXPIRED",
];

const playGaps = checkCoverage({ platform: "play", handledTypes: playHandledTypes });

console.log("--- Google Play gaps (expect none) ---");
console.log(JSON.stringify(playGaps, null, 2));
