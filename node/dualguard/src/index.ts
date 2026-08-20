export { analyzePackage } from "./analyzePackage.js";
export { scanNodeModules } from "./scanNodeModules.js";
export { findModuleScopeSingletonPatterns } from "./singletonPatterns.js";
export type {
  Finding,
  FindingKind,
  AnalyzePackageOptions,
  AnalyzePackageResult,
  ScanNodeModulesOptions,
  ScanNodeModulesResult,
} from "./types.js";
