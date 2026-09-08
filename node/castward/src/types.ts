export type FindingRule = "UC001" | "UC002";
export type FindingSeverity = "blocker" | "warning";

export interface Finding {
  rule: FindingRule;
  severity: FindingSeverity;
  file: string;
  line: number;
  column: number;
  sourceKind: string;
  castedType: string;
  message: string;
}

export interface AnalyzeResult {
  file: string;
  findings: Finding[];
}
