export { scan, UsageError } from "./scan.js";
export { loadDenyList } from "./denylist.js";
export { formatJson, formatText } from "./report.js";
export { walkNodeModules } from "./walker.js";
export type { InstalledPackage } from "./walker.js";
export type {
  Finding,
  FindingRule,
  InstallScriptEntry,
  Relationship,
  ScanOptions,
  ScanResult,
  ScriptType,
} from "./types.js";
