import { Node, SourceFile, SyntaxKind } from "ts-morph";
import { findResolverMaps, ResolverFunction } from "./resolverMap.js";
import { Finding } from "./types.js";

/** Callee name prefixes/shapes treated as an async fetch/query call, by heuristic. */
const ASYNC_CALL_PATTERN =
  /(^|[.(])(db|prisma|axios)\.|(^|[^.\w])fetch\(|\.findOne\(|\.findUnique\(|\.query\(/;

/** Recognizes `context.loaders.<name>.load(...)` style DataLoader usage. */
const LOADER_CALL_PATTERN = /\bloaders\.\w+\.load\(/;

/** Recognizes `new DataLoader(...)` construction anywhere in a module. */
const DATALOADER_CTOR_PATTERN = /\bnew\s+DataLoader\s*\(/;

export function analyzeSourceFile(sourceFile: SourceFile): Finding[] {
  const findings: Finding[] = [];
  const resolvers = findResolverMaps(sourceFile);
  if (resolvers.length === 0) return findings;

  const fileText = sourceFile.getFullText();
  const fileHasDataLoaderCtor = DATALOADER_CTOR_PATTERN.test(fileText);
  const filePath = sourceFile.getFilePath();

  for (const { typeName, fieldName, fn } of resolvers) {
    // GN002: DataLoader constructed inside the resolver body itself.
    for (const newExpr of fn.getDescendantsOfKind(SyntaxKind.NewExpression)) {
      const exprText = newExpr.getExpression().getText();
      if (exprText === "DataLoader") {
        const { line, column } = sourceFile.getLineAndColumnAtPos(newExpr.getStart());
        findings.push({
          rule: "GN002",
          severity: "warning",
          file: filePath,
          line,
          column,
          typeName,
          fieldName,
          message:
            `${typeName}.${fieldName}: a DataLoader instance is constructed inside this ` +
            "resolver function body. DataLoader batches/caches per-request, so it should be " +
            "created once per request (e.g. in the GraphQL context factory) or at module " +
            "scope, not re-created on every field resolution.",
        });
      }
    }

    // GN001: direct per-parent-row async call with no batching detected.
    const bodyText = fn.getBodyText() ?? fn.getText();
    const resolverHasLoaderCall = LOADER_CALL_PATTERN.test(bodyText);
    if (fileHasDataLoaderCtor || resolverHasLoaderCall) continue;

    const firstParamName = fn.getParameters()[0]?.getName();
    if (!firstParamName || firstParamName.startsWith("{")) {
      // Destructured or missing first parameter: we cannot reliably match a
      // per-item identifier access. Documented limitation (see DETAILS.md).
      continue;
    }

    const perItemAccess = new RegExp(`\\b${escapeRegExp(firstParamName)}\\s*\\.\\s*\\w+`);

    for (const call of fn.getDescendantsOfKind(SyntaxKind.CallExpression)) {
      const calleeText = call.getExpression().getText();
      if (!ASYNC_CALL_PATTERN.test(calleeText + "(")) continue;

      const argsText = call.getArguments().map((a) => a.getText()).join(", ");
      if (!perItemAccess.test(argsText)) continue;

      const { line, column } = sourceFile.getLineAndColumnAtPos(call.getStart());
      findings.push({
        rule: "GN001",
        severity: "blocker",
        file: filePath,
        line,
        column,
        typeName,
        fieldName,
        message:
          `${typeName}.${fieldName}: resolver calls "${calleeText}(...)" using ` +
          `"${firstParamName}"'s own identifier for every parent row, with no DataLoader ` +
          "or batching detected in this resolver or module. This runs once per parent row " +
          "(N+1 queries) instead of batching. Use a DataLoader (module-scoped or created " +
          "once per request in the GraphQL context) and call its .load(id) here instead.",
      });
      // Only report once per resolver to avoid noisy duplicate findings on
      // the same underlying N+1 shape within a single field resolver.
      break;
    }
  }

  return findings;
}

function escapeRegExp(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

export type { ResolverFunction };
