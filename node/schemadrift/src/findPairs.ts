import * as ts from "typescript";
import { extractZodShape } from "./zodShape.js";
import { extractInterfaceShape } from "./interfaceShape.js";
import type { Shape } from "./shape.js";

export interface SchemaDecl {
  name: string;
  baseName: string;
  shape: Shape;
  line: number;
}

export interface TypeDecl {
  name: string;
  shape: Shape;
  line: number;
}

export interface Pair {
  baseName: string;
  schema: SchemaDecl;
  type: TypeDecl;
}

export interface FileScan {
  fileName: string;
  schemas: SchemaDecl[];
  types: TypeDecl[];
}

const SCHEMA_SUFFIX = /Schema$/;

/**
 * Scans a single TypeScript source file for top-level Zod schema variable
 * declarations (`const XSchema = z.object({...})`) and interface/type-alias
 * declarations, extracting a normalized Shape for each.
 */
export function scanFile(fileName: string, sourceText: string): FileScan {
  const sourceFile = ts.createSourceFile(fileName, sourceText, ts.ScriptTarget.Latest, true, ts.ScriptKind.TS);
  const schemas: SchemaDecl[] = [];
  const types: TypeDecl[] = [];

  for (const stmt of sourceFile.statements) {
    if (ts.isVariableStatement(stmt)) {
      for (const decl of stmt.declarationList.declarations) {
        if (!decl.initializer || !ts.isIdentifier(decl.name)) continue;
        const name = decl.name.text;
        if (!SCHEMA_SUFFIX.test(name)) continue;
        const shape = extractZodShape(decl.initializer);
        if (!shape || shape.kind === "unresolved") continue;
        const line = sourceFile.getLineAndCharacterOfPosition(decl.getStart()).line + 1;
        schemas.push({ name, baseName: name.replace(SCHEMA_SUFFIX, ""), shape, line });
      }
    }

    if (ts.isInterfaceDeclaration(stmt) && stmt.name) {
      const shape = extractInterfaceShape(stmt);
      const line = sourceFile.getLineAndCharacterOfPosition(stmt.getStart()).line + 1;
      types.push({ name: stmt.name.text, shape, line });
    }

    if (ts.isTypeAliasDeclaration(stmt) && stmt.name) {
      const shape = extractInterfaceShape(stmt);
      const line = sourceFile.getLineAndCharacterOfPosition(stmt.getStart()).line + 1;
      types.push({ name: stmt.name.text, shape, line });
    }
  }

  return { fileName, schemas, types };
}

/**
 * Pairs schemas with their same-named counterpart type (a `UserSchema`
 * pairs with an `interface User` / `type User` in the same scan set).
 */
export function pairUp(scans: FileScan[]): Pair[] {
  const typesByName = new Map<string, TypeDecl>();
  for (const scan of scans) {
    for (const t of scan.types) {
      typesByName.set(t.name, t);
    }
  }

  const pairs: Pair[] = [];
  for (const scan of scans) {
    for (const schema of scan.schemas) {
      const type = typesByName.get(schema.baseName);
      if (type) {
        pairs.push({ baseName: schema.baseName, schema, type });
      }
    }
  }
  return pairs;
}
