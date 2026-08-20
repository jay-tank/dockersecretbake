export type DriftKind =
  | "missing-export"
  | "stale-export"
  | "type-mismatch"
  | "arity-mismatch";

export interface DriftFinding {
  kind: DriftKind;
  exportName: string;
  message: string;
  realType?: string;
  mockType?: string;
  realArity?: number;
  mockArity?: number;
}

export interface CheckDriftOptions {
  /**
   * Export names to ignore entirely (e.g. re-exported types that have no
   * runtime shape, or intentionally-partial test doubles).
   */
  ignore?: string[];
  /**
   * When true (default), a mock exporting fewer parameters than the real
   * function is still allowed (mocks may accept a subset). Set to false to
   * require exact arity parity.
   */
  allowNarrowerArity?: boolean;
}
