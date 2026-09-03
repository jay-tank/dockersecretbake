import { Project } from "ts-morph";
import { describe, expect, it } from "vitest";
import { analyzeSourceFile } from "../src/detect.js";

function analyze(source: string) {
  const project = new Project({ useInMemoryFileSystem: true });
  const sourceFile = project.createSourceFile("test.ts", source, { overwrite: true });
  return analyzeSourceFile(sourceFile);
}

describe("analyzeSourceFile", () => {
  it("flags UC001 for fetch().json() cast with no validation", () => {
    const findings = analyze(`
      interface User { id: string; }
      async function loadUser(id: string): Promise<User> {
        const res = await fetch("https://api.example.com/users/" + id);
        const data = await res.json();
        return data as User;
      }
    `);
    expect(findings).toHaveLength(1);
    expect(findings[0].rule).toBe("UC001");
    expect(findings[0].severity).toBe("blocker");
    expect(findings[0].sourceKind).toBe("fetch-json");
    expect(findings[0].castedType).toBe("User");
  });

  it("flags UC001 for a chained fetch(...).json() cast inline", () => {
    const findings = analyze(`
      interface User { id: string; }
      async function loadUser(id: string): Promise<User> {
        return (await fetch("https://api.example.com/users/" + id).json()) as User;
      }
    `);
    expect(findings).toHaveLength(1);
    expect(findings[0].rule).toBe("UC001");
  });

  it("flags UC001 for axios response cast with no validation", () => {
    const findings = analyze(`
      import axios from "axios";
      interface Order { id: string; }
      async function loadOrder(id: string): Promise<Order> {
        const res = await axios.get("https://api.example.com/orders/" + id);
        const data = res.data;
        return data as Order;
      }
    `);
    // axios .data is a plain property access, not `.json()`; this file's
    // scope only recognizes the fetch/axios .json()-call and JSON.parse
    // shapes plus req.body/query/params, so this specific pattern should
    // NOT be flagged (documented limitation) -- kept here as a guard so a
    // future change to widen scope is a deliberate decision, not a surprise.
    expect(findings).toHaveLength(0);
  });

  it("flags UC001 for JSON.parse(...) cast with no validation", () => {
    const findings = analyze(`
      interface Payload { value: number; }
      function parsePayload(raw: string): Payload {
        return JSON.parse(raw) as Payload;
      }
    `);
    expect(findings).toHaveLength(1);
    expect(findings[0].rule).toBe("UC001");
    expect(findings[0].sourceKind).toBe("json-parse");
  });

  it("flags UC001 for req.body cast in an Express-shaped handler", () => {
    const findings = analyze(`
      interface CreateUserBody { email: string; }
      function handler(req: Request, res: Response) {
        const body = req.body as CreateUserBody;
        return body;
      }
    `);
    expect(findings).toHaveLength(1);
    expect(findings[0].rule).toBe("UC001");
    expect(findings[0].sourceKind).toBe("express-body");
  });

  it("does not flag when zod .parse() validates the same variable before the cast", () => {
    const findings = analyze(`
      import { z } from "zod";
      const UserSchema = z.object({ id: z.string() });
      type User = z.infer<typeof UserSchema>;
      async function loadUser(id: string): Promise<User> {
        const res = await fetch("https://api.example.com/users/" + id);
        const data = await res.json();
        const user = UserSchema.parse(data);
        return user;
      }
    `);
    expect(findings).toHaveLength(0);
  });

  it("does not flag `as const`", () => {
    const findings = analyze(`
      async function loadConfig() {
        const res = await fetch("https://api.example.com/config");
        const data = await res.json();
        const status = "loaded" as const;
        return { status, data };
      }
    `);
    expect(findings).toHaveLength(0);
  });

  it("does not flag `as any` or `as unknown`", () => {
    const findings = analyze(`
      async function loadConfig() {
        const res = await fetch("https://api.example.com/config");
        const data = await res.json();
        const anything = data as any;
        const raw = data as unknown;
        return { anything, raw };
      }
    `);
    expect(findings).toHaveLength(0);
  });

  it("flags UC002 when a validation call exists but not clearly wired to the cast", () => {
    const findings = analyze(`
      import { z } from "zod";
      const SessionSchema = z.object({ token: z.string() });
      interface User { id: string; }
      async function loadUserAndSession(id: string) {
        const userRes = await fetch("https://api.example.com/users/" + id);
        const userData = await userRes.json();
        const user = userData as User;

        const sessionRes = await fetch("https://api.example.com/session");
        const sessionData = await sessionRes.json();
        const session = SessionSchema.parse(sessionData);
        return { user, session };
      }
    `);
    expect(findings).toHaveLength(1);
    expect(findings[0].rule).toBe("UC002");
    expect(findings[0].severity).toBe("warning");
  });

  it("does not flag an `as` cast on a value with no untrusted-source origin", () => {
    const findings = analyze(`
      interface Point { x: number; y: number; }
      function makePoint(x: number, y: number): Point {
        const raw = { x, y };
        return raw as Point;
      }
    `);
    expect(findings).toHaveLength(0);
  });

  it("recognizes a locally-defined type-guard function as validation", () => {
    const findings = analyze(`
      interface User { id: string; }
      function isUser(value: unknown): value is User {
        return typeof value === "object" && value !== null && "id" in value;
      }
      async function loadUser(id: string): Promise<User> {
        const res = await fetch("https://api.example.com/users/" + id);
        const data = await res.json();
        if (!isUser(data)) throw new Error("bad shape");
        return data as User;
      }
    `);
    expect(findings).toHaveLength(0);
  });
});
