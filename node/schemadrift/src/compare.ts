import type { Shape } from "./shape.js";

export type Violation =
  | { kind: "missing-in-schema"; path: string; interfaceType: string }
  | { kind: "missing-in-interface"; path: string; schemaType: string }
  | { kind: "optional-mismatch"; path: string; schemaOptional: boolean; interfaceOptional: boolean }
  | { kind: "type-mismatch"; path: string; schemaType: string; interfaceType: string };

/**
 * Structurally compares a Zod-derived Shape against a hand-written
 * interface/type-alias Shape and returns every point of drift found.
 * Both shapes must be `object` at the top level (v0.1 only supports
 * object schemas paired with object/interface types).
 */
export function compareShapes(schemaShape: Shape, interfaceShape: Shape, path = ""): Violation[] {
  const violations: Violation[] = [];

  if (schemaShape.kind === "unresolved" || interfaceShape.kind === "unresolved") {
    return violations; // can't compare what we couldn't parse — don't false-positive
  }

  if (schemaShape.kind === "object" && interfaceShape.kind === "object") {
    const schemaKeys = new Set(Object.keys(schemaShape.props));
    const interfaceKeys = new Set(Object.keys(interfaceShape.props));

    for (const key of interfaceKeys) {
      if (!schemaKeys.has(key)) {
        violations.push({
          kind: "missing-in-schema",
          path: joinPath(path, key),
          interfaceType: describe(interfaceShape.props[key].type),
        });
      }
    }

    for (const key of schemaKeys) {
      const propPath = joinPath(path, key);
      if (!interfaceKeys.has(key)) {
        violations.push({
          kind: "missing-in-interface",
          path: propPath,
          schemaType: describe(schemaShape.props[key].type),
        });
        continue;
      }

      const schemaProp = schemaShape.props[key];
      const interfaceProp = interfaceShape.props[key];

      if (schemaProp.optional !== interfaceProp.optional) {
        violations.push({
          kind: "optional-mismatch",
          path: propPath,
          schemaOptional: schemaProp.optional,
          interfaceOptional: interfaceProp.optional,
        });
      }

      violations.push(...compareShapes(schemaProp.type, interfaceProp.type, propPath));
    }
    return violations;
  }

  if (!shapesEquivalent(schemaShape, interfaceShape)) {
    violations.push({
      kind: "type-mismatch",
      path: path || "(root)",
      schemaType: describe(schemaShape),
      interfaceType: describe(interfaceShape),
    });
  }

  return violations;
}

function shapesEquivalent(a: Shape, b: Shape): boolean {
  if (a.kind !== b.kind) {
    // allow enum vs union-of-literals equivalence
    if (a.kind === "enum" && b.kind === "union") {
      return b.options.every((o) => o.kind === "literal" && a.values.includes(o.value));
    }
    if (b.kind === "enum" && a.kind === "union") {
      return a.options.every((o) => o.kind === "literal" && b.values.includes(o.value));
    }
    return false;
  }
  switch (a.kind) {
    case "primitive":
      return a.name === (b as typeof a).name;
    case "literal":
      return a.value === (b as typeof a).value;
    case "enum":
      return JSON.stringify([...a.values].sort()) === JSON.stringify([...(b as typeof a).values].sort());
    case "array":
      return shapesEquivalent(a.element, (b as typeof a).element);
    case "union": {
      const bu = b as typeof a;
      if (a.options.length !== bu.options.length) return false;
      return a.options.every((opt) => bu.options.some((o) => shapesEquivalent(opt, o)));
    }
    case "object":
      return true; // handled recursively above; reaching here means both are objects nested oddly
    default:
      return true;
  }
}

function describe(shape: Shape): string {
  switch (shape.kind) {
    case "primitive":
      return shape.name;
    case "literal":
      return JSON.stringify(shape.value);
    case "enum":
      return `enum(${shape.values.join(" | ")})`;
    case "array":
      return `${describe(shape.element)}[]`;
    case "union":
      return shape.options.map(describe).join(" | ");
    case "object":
      return "object";
    case "unresolved":
      return "unknown";
  }
}

function joinPath(base: string, key: string): string {
  return base ? `${base}.${key}` : key;
}
