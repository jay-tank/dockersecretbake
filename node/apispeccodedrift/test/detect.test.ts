import { Project } from "ts-morph";
import { describe, expect, it } from "vitest";
import { collectRoutesFromFile } from "../src/detect.js";

function routesFor(source: string) {
  const project = new Project({ useInMemoryFileSystem: true });
  const sourceFile = project.createSourceFile("app.ts", source);
  return collectRoutesFromFile(sourceFile);
}

describe("collectRoutesFromFile", () => {
  it("collects app.get/post/put/delete/patch registrations", () => {
    const routes = routesFor(`
      const app = express();
      app.get("/users", handler);
      app.post("/users", handler);
      app.put("/users/:id", handler);
      app.delete("/users/:id", handler);
      app.patch("/users/:id", handler);
    `);

    expect(routes).toHaveLength(5);
    expect(routes.map((r) => r.method)).toEqual(["get", "post", "put", "delete", "patch"]);
  });

  it("collects router.get/post/... registrations for express.Router()", () => {
    const routes = routesFor(`
      const router = express.Router();
      router.get("/nested", handler);
    `);
    expect(routes).toHaveLength(1);
    expect(routes[0].rawPath).toBe("/nested");
  });

  it("normalizes :param paths (already canonical, unchanged)", () => {
    const routes = routesFor(`
      const app = express();
      app.get("/users/:id", handler);
    `);
    expect(routes[0].normalizedPath).toBe("/users/:id");
  });

  it("skips routes with a non-literal (dynamic) path", () => {
    const routes = routesFor(`
      const app = express();
      const path = "/users";
      app.get(path, handler);
      app.get(\`/users/\${id}\`, handler);
    `);
    expect(routes).toHaveLength(0);
  });

  it("ignores app.use(...) calls entirely (not a route registration)", () => {
    const routes = routesFor(`
      const app = express();
      app.use(helmet());
      app.get("/users", handler);
    `);
    expect(routes).toHaveLength(1);
  });

  it("records line and column of the route registration", () => {
    const routes = routesFor(`const app = express();
app.get("/users", handler);`);
    expect(routes[0].line).toBe(2);
    expect(routes[0].column).toBe(1);
  });
});
