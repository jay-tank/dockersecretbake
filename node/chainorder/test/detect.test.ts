import { Project } from "ts-morph";
import { describe, expect, it } from "vitest";
import { analyzeSourceFile, collectEvents } from "../src/detect.js";

function analyze(source: string) {
  const project = new Project({ useInMemoryFileSystem: true });
  const sourceFile = project.createSourceFile("app.ts", source);
  return analyzeSourceFile(sourceFile);
}

function events(source: string) {
  const project = new Project({ useInMemoryFileSystem: true });
  const sourceFile = project.createSourceFile("app.ts", source);
  return collectEvents(sourceFile);
}

describe("analyzeSourceFile", () => {
  it("flags a route registered before helmet() with MO001", () => {
    const findings = analyze(`
      const app = express();
      app.get("/admin", handler);
      app.use(helmet());
    `);

    const mo001 = findings.filter((f) => f.rule === "MO001" && f.category === "helmet");
    expect(mo001).toHaveLength(1);
    expect(mo001[0].severity).toBe("blocker");
    expect(mo001[0].path).toBe("/admin");
    expect(mo001[0].line).toBe(3);
    expect(mo001[0].laterRegistrationLine).toBe(4);
  });

  it("flags a route registered before an auth middleware with MO001", () => {
    const findings = analyze(`
      const app = express();
      app.get("/secret", handler);
      app.use(authenticate);
    `);

    const auth = findings.filter((f) => f.category === "auth" && f.rule === "MO001");
    expect(auth).toHaveLength(1);
  });

  it("flags a route registered before cors() with MO001", () => {
    const findings = analyze(`
      const app = express();
      app.get("/data", handler);
      app.use(cors());
    `);

    const corsFindings = findings.filter((f) => f.category === "cors" && f.rule === "MO001");
    expect(corsFindings).toHaveLength(1);
  });

  it("flags a route registered before a rate limiter with MO002 only", () => {
    const findings = analyze(`
      const app = express();
      app.use(helmet());
      app.use(cors());
      app.use(authenticate);
      app.post("/login", handler);
      app.use(rateLimit({ max: 100 }));
    `);

    expect(findings.filter((f) => f.rule === "MO001")).toHaveLength(0);
    const mo002 = findings.filter((f) => f.rule === "MO002");
    expect(mo002).toHaveLength(1);
    expect(mo002[0].severity).toBe("warning");
  });

  it("produces no findings when all security middleware precede all routes", () => {
    const findings = analyze(`
      const app = express();
      app.use(helmet());
      app.use(cors());
      app.use(rateLimit({ max: 100 }));
      app.use(authenticate);
      app.get("/admin", handler);
      app.post("/login", handler);
    `);

    expect(findings).toHaveLength(0);
  });

  it("does not flag routes for unrelated (non-security) middleware ordering", () => {
    const findings = analyze(`
      const app = express();
      app.use(helmet());
      app.use(cors());
      app.use(rateLimit({ max: 100 }));
      app.use(authenticate);
      app.get("/admin", handler);
      app.use(morgan("combined"));
      app.use(compression());
    `);

    expect(findings).toHaveLength(0);
  });

  it("works on router.use/router.get for an express.Router() instance", () => {
    const findings = analyze(`
      const router = express.Router();
      router.get("/nested", handler);
      router.use(helmet());
    `);

    expect(findings.filter((f) => f.rule === "MO001" && f.category === "helmet")).toHaveLength(1);
  });

  it("reports no laterRegistrationLine when the middleware is never registered at all", () => {
    const findings = analyze(`
      const app = express();
      app.get("/admin", handler);
    `);

    const helmetFinding = findings.find((f) => f.category === "helmet");
    expect(helmetFinding).toBeDefined();
    expect(helmetFinding!.laterRegistrationLine).toBeNull();
    expect(helmetFinding!.message).toContain("before any helmet()");
  });
});

describe("collectEvents", () => {
  it("reports expressAppFound = false for a file with no app/router calls", () => {
    const { expressAppFound } = events(`
      function authenticate(req, res, next) { next(); }
    `);
    expect(expressAppFound).toBe(false);
  });

  it("reports expressAppFound = true when app.use is present", () => {
    const { expressAppFound } = events(`
      const app = express();
      app.use(helmet());
    `);
    expect(expressAppFound).toBe(true);
  });
});
