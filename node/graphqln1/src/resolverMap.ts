import {
  FunctionExpression,
  ArrowFunction,
  MethodDeclaration,
  Node,
  ObjectLiteralExpression,
  SourceFile,
  SyntaxKind,
} from "ts-morph";

export type ResolverFunction = FunctionExpression | ArrowFunction | MethodDeclaration;

export interface ResolverEntry {
  typeName: string;
  fieldName: string;
  fn: ResolverFunction;
}

function isFunctionLike(node: Node): node is ResolverFunction {
  return (
    Node.isArrowFunction(node) ||
    Node.isFunctionExpression(node) ||
    Node.isMethodDeclaration(node)
  );
}

/**
 * Recognizes the standard graphql-js / Apollo Server "resolver map" shape:
 *
 *   const resolvers = {
 *     Query: { ... },
 *     User: {
 *       posts: (parent, args, context, info) => { ... },
 *     },
 *   };
 *
 * Heuristic: any object literal whose properties are ALL themselves object
 * literals, and whose nested properties are ALL function-like (arrow
 * function, function expression, or object-method shorthand) with at least
 * one parameter. This deliberately does not require the outer keys to be
 * named "Query"/"Mutation" (custom scalar/type names are common), but does
 * require the two-level nesting shape that distinguishes a resolver map from
 * an arbitrary config object.
 *
 * Class-based decorator resolvers (TypeGraphQL/NestJS `@Resolver()` /
 * `@FieldResolver()`) are NOT recognized by this function — see the v0.1
 * scope note in DETAILS.md.
 */
export function findResolverMaps(sourceFile: SourceFile): ResolverEntry[] {
  const entries: ResolverEntry[] = [];
  const objectLiterals = sourceFile.getDescendantsOfKind(SyntaxKind.ObjectLiteralExpression);

  for (const obj of objectLiterals) {
    if (!looksLikeResolverMap(obj)) continue;

    for (const typeProp of obj.getProperties()) {
      if (!Node.isPropertyAssignment(typeProp)) continue;
      const typeName = typeProp.getName();
      const typeValue = typeProp.getInitializer();
      if (!typeValue || !Node.isObjectLiteralExpression(typeValue)) continue;

      for (const fieldProp of typeValue.getProperties()) {
        let fieldName: string | undefined;
        let fn: ResolverFunction | undefined;

        if (Node.isMethodDeclaration(fieldProp)) {
          fieldName = fieldProp.getName();
          fn = fieldProp;
        } else if (Node.isPropertyAssignment(fieldProp)) {
          const init = fieldProp.getInitializer();
          if (init && isFunctionLike(init)) {
            fieldName = fieldProp.getName();
            fn = init;
          }
        }

        if (fieldName && fn) {
          entries.push({ typeName, fieldName, fn });
        }
      }
    }
  }

  return entries;
}

function looksLikeResolverMap(obj: ObjectLiteralExpression): boolean {
  const typeProps = obj.getProperties();
  if (typeProps.length === 0) return false;

  let sawAtLeastOneResolverField = false;

  for (const typeProp of typeProps) {
    if (!Node.isPropertyAssignment(typeProp)) return false;
    const typeValue = typeProp.getInitializer();
    if (!typeValue || !Node.isObjectLiteralExpression(typeValue)) return false;

    const fieldProps = typeValue.getProperties();
    if (fieldProps.length === 0) return false;

    for (const fieldProp of fieldProps) {
      if (Node.isMethodDeclaration(fieldProp)) {
        sawAtLeastOneResolverField = true;
        continue;
      }
      if (Node.isPropertyAssignment(fieldProp)) {
        const init = fieldProp.getInitializer();
        if (init && isFunctionLike(init)) {
          sawAtLeastOneResolverField = true;
          continue;
        }
      }
      return false;
    }
  }

  return sawAtLeastOneResolverField;
}
