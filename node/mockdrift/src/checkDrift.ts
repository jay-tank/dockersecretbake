import type { CheckDriftOptions, DriftFinding } from "./types.js";

/**
 * Compares the runtime exported shape of a real module against a manual
 * mock / test-double module and reports where the mock has drifted:
 *
 *  - missing-export:  the real module exports something the mock doesn't
 *                      (tests against the mock silently skip coverage of it)
 *  - stale-export:     the mock exports something the real module no longer
 *                      does (a removed/renamed real export, mock still lies)
 *  - type-mismatch:    same key, but real vs. mock disagree on typeof
 *                      (e.g. real is now a function, mock is a plain object)
 *  - arity-mismatch:   both are functions, but parameter counts differ,
 *                      meaning the mock's call signature no longer matches
 *
 * Both arguments are plain exports objects (`import * as real from "..."`),
 * so this works regardless of how the modules were loaded (ESM, CJS via
 * interop, ts-node, tsx, ...).
 */
export function checkDrift(
  realExports: Record<string, unknown>,
  mockExports: Record<string, unknown>,
  options: CheckDriftOptions = {},
): DriftFinding[] {
  const ignore = new Set(options.ignore ?? []);
  const allowNarrowerArity = options.allowNarrowerArity ?? true;
  const findings: DriftFinding[] = [];

  const realKeys = Object.keys(realExports).filter((k) => !ignore.has(k));
  const mockKeys = Object.keys(mockExports).filter((k) => !ignore.has(k));
  const mockKeySet = new Set(mockKeys);
  const realKeySet = new Set(realKeys);

  for (const key of realKeys) {
    if (!mockKeySet.has(key)) {
      findings.push({
        kind: "missing-export",
        exportName: key,
        message: `real module exports "${key}" but the mock does not — tests using the mock get no coverage for it`,
      });
      continue;
    }

    const realValue = realExports[key];
    const mockValue = mockExports[key];
    const realType = typeof realValue;
    const mockType = typeof mockValue;

    if (realType !== mockType) {
      findings.push({
        kind: "type-mismatch",
        exportName: key,
        message: `"${key}" is a ${realType} in the real module but a ${mockType} in the mock`,
        realType,
        mockType,
      });
      continue;
    }

    if (realType === "function") {
      const realArity = (realValue as (...args: unknown[]) => unknown).length;
      const mockArity = (mockValue as (...args: unknown[]) => unknown).length;
      const narrower = mockArity < realArity;
      if (realArity !== mockArity && !(allowNarrowerArity && narrower)) {
        findings.push({
          kind: "arity-mismatch",
          exportName: key,
          message: `"${key}" takes ${realArity} parameter(s) in the real module but ${mockArity} in the mock`,
          realArity,
          mockArity,
        });
      }
    }
  }

  for (const key of mockKeys) {
    if (!realKeySet.has(key)) {
      findings.push({
        kind: "stale-export",
        exportName: key,
        message: `mock exports "${key}" but the real module no longer does — the mock is stale`,
      });
    }
  }

  return findings;
}
