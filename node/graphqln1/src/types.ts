export type FindingRule = "GN001" | "GN002";
export type FindingSeverity = "blocker" | "warning";

export interface Finding {
  rule: FindingRule;
  severity: FindingSeverity;
  file: string;
  line: number;
  column: number;
  typeName: string;
  fieldName: string;
  message: string;
}

export interface AnalyzeResult {
  file: string;
  findings: Finding[];
}
