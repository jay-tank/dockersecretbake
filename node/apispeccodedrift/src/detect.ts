import { CallExpression, Node, Project, SourceFile, SyntaxKind } from "ts-morph";
import { normalizePath } from "./normalize.js";
import { HttpMethod, RouteRegistration } from "./types.js";

const HTTP_METHODS = new Set<HttpMethod>(["get", "post", "put", "delete", "patch"]);

/**
 * Determines whether a call expression is `<identifier>.get/post/put/delete/patch(...)`
 * for an Express-shaped `app`/`router` object. Mirrors the recognition
 * pattern used by `middlewareordergap`: no full type-checking, just the
 * `<identifier>.<method>(...)` call shape (the identifier is typically
 * `app` or `router`, including one created via `express.Router()`).
 */
function getRouteMethodCall(call: CallExpression): { method: HttpMethod } | null {
  const expr = call.getExpression();
  const text = expr.getText();
  const match = text.match(/^[A-Za-z_$][\w$]*\.(get|post|put|delete|patch)$/);
  if (!match) return null;
  const method = match[1] as HttpMethod;
  if (!HTTP_METHODS.has(method)) return null;
  return { method };
}

function extractPathLiteral(arg: Node | undefined): string | null {
  if (!arg) return null;
  if (Node.isStringLiteral(arg)) {
    return arg.getLiteralText();
  }
  return null;
}

/**
 * Walks a single source file for every `app.get/post/put/delete/patch(...)`
 * or `router.get/post/put/delete/patch(...)` route registration with a
 * string-literal path.
 */
export function collectRoutesFromFile(sourceFile: SourceFile): RouteRegistration[] {
  const calls = sourceFile.getDescendantsOfKind(SyntaxKind.CallExpression);
  const routes: RouteRegistration[] = [];
  const filePath = sourceFile.getFilePath();

  for (const call of calls) {
    const routeCall = getRouteMethodCall(call);
    if (!routeCall) continue;

    const args = call.getArguments();
    const rawPath = extractPathLiteral(args[0]);
    if (rawPath === null) continue; // non-literal path, out of scope for v0.1 (see DETAILS.md)

    const { line, column } = sourceFile.getLineAndColumnAtPos(call.getStart());
    routes.push({
      method: routeCall.method,
      rawPath,
      normalizedPath: normalizePath(rawPath),
      file: filePath,
      line,
      column,
    });
  }

  return routes;
}

/**
 * Recursively scans `sourceDir` for all `.ts`/`.js` source files (excluding
 * `node_modules`, `dist`, and dotfile directories) and aggregates every
 * Express route registration found across ALL of them.
 *
 * Unlike middlewareordergap's deliberate single-file scope (which analyzes
 * middleware-vs-route *ordering within one file*, where ordering only makes
 * sense per-file), apispeccodedrift asks a fundamentally app-wide question —
 * "does this endpoint exist anywhere in the running app?" — so it must
 * aggregate route registrations across every file that might register one,
 * regardless of how routers are split up and mounted. See DETAILS.md.
 */
export function collectRoutesFromDirectory(sourceDir: string): {
  routes: RouteRegistration[];
  filesScanned: number;
} {
  const project = new Project({
    useInMemoryFileSystem: false,
    skipAddingFilesFromTsConfig: true,
    compilerOptions: {
      allowJs: true,
      checkJs: false,
    },
  });

  project.addSourceFilesAtPaths([
    `${sourceDir.replace(/\/$/, "")}/**/*.ts`,
    `${sourceDir.replace(/\/$/, "")}/**/*.js`,
    `!${sourceDir.replace(/\/$/, "")}/**/node_modules/**`,
    `!${sourceDir.replace(/\/$/, "")}/**/dist/**`,
  ]);

  const sourceFiles = project.getSourceFiles();
  const routes: RouteRegistration[] = [];
  for (const sourceFile of sourceFiles) {
    routes.push(...collectRoutesFromFile(sourceFile));
  }

  return { routes, filesScanned: sourceFiles.length };
}
