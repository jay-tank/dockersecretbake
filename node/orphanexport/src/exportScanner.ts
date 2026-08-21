import { Project, Node, ExportedDeclarations } from "ts-morph";
import { ExportedSymbol, ExportKind } from "./types.js";

function classify(decl: Node): ExportKind {
  if (Node.isFunctionDeclaration(decl)) return "function";
  if (Node.isClassDeclaration(decl)) return "class";
  if (Node.isInterfaceDeclaration(decl)) return "interface";
  if (Node.isTypeAliasDeclaration(decl)) return "type";
  if (Node.isEnumDeclaration(decl)) return "enum";
  if (Node.isVariableDeclaration(decl)) {
    const stmt = decl.getVariableStatement();
    const kind = stmt?.getDeclarationKind();
    if (kind === "const") return "const";
    if (kind === "let") return "let";
    if (kind === "var") return "var";
    return "const";
  }
  return "unknown";
}

/** Best-effort identifier name for a declaration, used for anonymous default exports. */
function declaredName(decl: Node): string | undefined {
  if (
    Node.isFunctionDeclaration(decl) ||
    Node.isClassDeclaration(decl) ||
    Node.isInterfaceDeclaration(decl) ||
    Node.isTypeAliasDeclaration(decl) ||
    Node.isEnumDeclaration(decl) ||
    Node.isVariableDeclaration(decl)
  ) {
    return decl.getName();
  }
  return undefined;
}

/**
 * Parses the given entry point file with ts-morph and enumerates its
 * exported symbols: top-level named exports, `export { a, b }` re-export
 * statements, and the default export (handled by its declared identifier
 * name when one exists, e.g. `export default function myThing() {}` is
 * recorded as `myThing`; a fully anonymous default export, e.g.
 * `export default class {}` or `export default 42`, is recorded under the
 * literal name "default" since there is no identifier to look for in
 * documentation text).
 */
export function scanEntryPointExports(entryFile: string): ExportedSymbol[] {
  const project = new Project({
    skipAddingFilesFromTsConfig: true,
    compilerOptions: {
      allowJs: true,
      declaration: false,
    },
  });

  const sourceFile = project.addSourceFileAtPath(entryFile);
  const exportedDeclarations = sourceFile.getExportedDeclarations();

  const symbols: ExportedSymbol[] = [];
  const seen = new Set<string>();

  for (const [exportName, declarations] of exportedDeclarations) {
    const decl = declarations[0] as unknown as Node | undefined;
    if (!decl) continue;

    const isDefault = exportName === "default";
    const kind: ExportKind = isDefault && classify(decl) === "unknown" ? "default" : classify(decl);
    const name = isDefault ? declaredName(decl) ?? "default" : exportName;

    const dedupeKey = `${name}:${isDefault}`;
    if (seen.has(dedupeKey)) continue;
    seen.add(dedupeKey);

    const line = decl.getStartLineNumber();
    symbols.push({ name, kind, line, isDefault });
  }

  return symbols.sort((a, b) => a.line - b.line || a.name.localeCompare(b.name));
}

export type { ExportedDeclarations };
