export { checkDrift } from "./checkDrift.js";
export type { DriftReport, CheckResult } from "./checkDrift.js";
export { compareShapes } from "./compare.js";
export type { Violation } from "./compare.js";
export { scanFile, pairUp } from "./findPairs.js";
export type { Pair, SchemaDecl, TypeDecl, FileScan } from "./findPairs.js";
export { extractZodShape } from "./zodShape.js";
export { extractInterfaceShape } from "./interfaceShape.js";
export type { Shape, PropShape } from "./shape.js";
