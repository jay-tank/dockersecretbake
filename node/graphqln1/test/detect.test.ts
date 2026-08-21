import { Project } from "ts-morph";
import { describe, expect, it } from "vitest";
import { analyzeSourceFile } from "../src/detect.js";

function analyze(source: string) {
  const project = new Project({ useInMemoryFileSystem: true });
  const sf = project.createSourceFile("r.ts", source);
  return analyzeSourceFile(sf);
}

describe("analyzeSourceFile", () => {
  it("flags GN001 for a direct per-parent-row db call with no batching", () => {
    const findings = analyze(`
      export const resolvers = {
        User: {
          posts: async (parent, args, context) => {
            return context.db.post.findMany({ where: { authorId: parent.id } });
          },
        },
      };
    `);

    expect(findings).toHaveLength(1);
    expect(findings[0].rule).toBe("GN001");
    expect(findings[0].severity).toBe("blocker");
    expect(findings[0].typeName).toBe("User");
    expect(findings[0].fieldName).toBe("posts");
  });

  it("flags GN001 for fetch() keyed on the parent's identifier", () => {
    const findings = analyze(`
      export const resolvers = {
        User: {
          avatar: async (root, args, context) => {
            return fetch("https://api.example.com/avatars/" + root.id);
          },
        },
      };
    `);

    expect(findings.some((f) => f.rule === "GN001")).toBe(true);
  });

  it("does not flag a resolver with no per-parent-row identifier access", () => {
    const findings = analyze(`
      export const resolvers = {
        Query: {
          users: async (parent, args, context) => {
            return context.db.user.findMany();
          },
        },
      };
    `);

    expect(findings.filter((f) => f.rule === "GN001")).toHaveLength(0);
  });

  it("does not flag a resolver using context.loaders.<name>.load(...)", () => {
    const findings = analyze(`
      export const resolvers = {
        User: {
          posts: async (parent, args, context) => {
            return context.loaders.posts.load(parent.id);
          },
        },
      };
    `);

    expect(findings.filter((f) => f.rule === "GN001")).toHaveLength(0);
  });

  it("does not flag GN001 when a DataLoader is constructed anywhere in the module", () => {
    const findings = analyze(`
      import DataLoader from "dataloader";
      const loader = new DataLoader(async (ids) => []);
      export const resolvers = {
        User: {
          posts: async (parent, args, context) => {
            return context.db.post.findMany({ where: { authorId: parent.id } });
          },
        },
      };
    `);

    expect(findings.filter((f) => f.rule === "GN001")).toHaveLength(0);
  });

  it("flags GN002 when DataLoader is constructed inside the resolver body", () => {
    const findings = analyze(`
      import DataLoader from "dataloader";
      export const resolvers = {
        User: {
          posts: async (parent, args, context) => {
            const loader = new DataLoader(async (ids) => []);
            return loader.load(parent.id);
          },
        },
      };
    `);

    const gn002 = findings.filter((f) => f.rule === "GN002");
    expect(gn002).toHaveLength(1);
    expect(gn002[0].severity).toBe("warning");
  });

  it("does not flag GN002 when DataLoader is constructed at module scope", () => {
    const findings = analyze(`
      import DataLoader from "dataloader";
      const loader = new DataLoader(async (ids) => []);
      export const resolvers = {
        User: {
          posts: async (parent, args, context) => {
            return loader.load(parent.id);
          },
        },
      };
    `);

    expect(findings.filter((f) => f.rule === "GN002")).toHaveLength(0);
  });

  it("skips resolvers whose first parameter is destructured (documented limitation)", () => {
    const findings = analyze(`
      export const resolvers = {
        User: {
          posts: async ({ id }, args, context) => {
            return context.db.post.findMany({ where: { authorId: id } });
          },
        },
      };
    `);

    expect(findings.filter((f) => f.rule === "GN001")).toHaveLength(0);
  });

  it("returns no findings for a file with no resolver map shape", () => {
    const findings = analyze(`
      export function helper(x: number) {
        return x + 1;
      }
    `);

    expect(findings).toHaveLength(0);
  });
});
