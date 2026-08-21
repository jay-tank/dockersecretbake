export { analyze } from "./analyze.js";
export type { AnalyzeOptions } from "./analyze.js";
export { scanEntryPointExports } from "./exportScanner.js";
export { isDocumented } from "./docMatcher.js";
export { loadDocSources, findPackageRoot } from "./docSources.js";
export type { DocSourcesOptions, DocSourcesResult } from "./docSources.js";
export type { AnalyzeResult, Finding, ExportedSymbol, ExportKind } from "./types.js";
