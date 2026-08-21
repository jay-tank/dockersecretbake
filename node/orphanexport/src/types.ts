export type ExportKind =
  | "function"
  | "class"
  | "interface"
  | "type"
  | "const"
  | "let"
  | "var"
  | "enum"
  | "default"
  | "unknown";

export interface ExportedSymbol {
  /** The identifier used to reference this export (the declared name, not "default" unless anonymous). */
  name: string;
  kind: ExportKind;
  /** 1-based line number of the declaration in the entry point file. */
  line: number;
  /** True if this symbol is (also) the module's default export. */
  isDefault: boolean;
}

export interface Finding {
  rule: "OE001";
  severity: "warning";
  name: string;
  kind: ExportKind;
  line: number;
  file: string;
  message: string;
}

export interface AnalyzeResult {
  entryFile: string;
  readmeSources: string[];
  exportsChecked: number;
  findings: Finding[];
}
