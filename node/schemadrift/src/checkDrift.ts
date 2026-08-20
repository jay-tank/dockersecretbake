import { scanFile, pairUp, type FileScan } from "./findPairs.js";
import { compareShapes, type Violation } from "./compare.js";

export interface DriftReport {
  file: string;
  baseName: string;
  schemaName: string;
  typeName: string;
  violations: Violation[];
}

export interface CheckResult {
  reports: DriftReport[];
  pairsChecked: number;
}

/**
 * Checks a set of in-memory TypeScript sources for drift between Zod
 * schemas (`FooSchema`) and their paired hand-written interface/type
 * (`Foo`). Only pairs found *within the provided source set* are checked —
 * pass all relevant files together (e.g. via a glob) for cross-file pairs.
 */
export function checkDrift(sources: { fileName: string; text: string }[]): CheckResult {
  const scans: FileScan[] = sources.map((s) => scanFile(s.fileName, s.text));
  const pairs = pairUp(scans);

  const reports: DriftReport[] = [];
  for (const pair of pairs) {
    const violations = compareShapes(pair.schema.shape, pair.type.shape);
    if (violations.length > 0) {
      reports.push({
        file: sources.find((s) => scans.some((sc) => sc.fileName === s.fileName))?.fileName ?? "",
        baseName: pair.baseName,
        schemaName: pair.schema.name,
        typeName: pair.type.name,
        violations,
      });
    }
  }

  return { reports, pairsChecked: pairs.length };
}
