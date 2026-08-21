import { Project } from "ts-morph";
import { describe, expect, it } from "vitest";
import { findResolverMaps } from "../src/resolverMap.js";

function project(): Project {
  return new Project({ useInMemoryFileSystem: true });
}

describe("findResolverMaps", () => {
  it("recognizes a plain resolver map with arrow function fields", () => {
    const p = project();
    const sf = p.createSourceFile(
      "r.ts",
      `
      export const resolvers = {
        Query: {
          users: (parent, args, context) => [],
        },
        User: {
          posts: (parent, args, context) => [],
        },
      };
      `,
    );

    const entries = findResolverMaps(sf);
    expect(entries).toHaveLength(2);
    expect(entries.map((e) => `${e.typeName}.${e.fieldName}`).sort()).toEqual([
      "Query.users",
      "User.posts",
    ]);
  });

  it("recognizes object-method shorthand resolver fields", () => {
    const p = project();
    const sf = p.createSourceFile(
      "r.ts",
      `
      export const resolvers = {
        User: {
          posts(parent, args, context) {
            return [];
          },
        },
      };
      `,
    );

    const entries = findResolverMaps(sf);
    expect(entries).toHaveLength(1);
    expect(entries[0].fieldName).toBe("posts");
  });

  it("does not match an arbitrary non-resolver object literal", () => {
    const p = project();
    const sf = p.createSourceFile(
      "r.ts",
      `
      export const config = {
        server: { port: 3000, host: "localhost" },
        db: { url: "postgres://localhost" },
      };
      `,
    );

    expect(findResolverMaps(sf)).toHaveLength(0);
  });

  it("does not match an object literal with non-function field values", () => {
    const p = project();
    const sf = p.createSourceFile(
      "r.ts",
      `
      export const shapes = {
        User: { id: "scalar-type-marker" },
      };
      `,
    );

    expect(findResolverMaps(sf)).toHaveLength(0);
  });
});
