export { checkDocs } from "./checkDocs.js";
export { checkStaleNpmScripts } from "./rules/staleNpmScripts.js";
export { checkStaleEnvVars } from "./rules/staleEnvVars.js";
export type {
  CheckDocsOptions,
} from "./checkDocs.js";
export type {
  Violation,
  PackageJsonLike,
  CheckStaleNpmScriptsOptions,
  CheckStaleEnvVarsOptions,
} from "./types.js";
