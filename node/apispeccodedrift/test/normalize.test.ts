import { describe, expect, it } from "vitest";
import { normalizePath, operationKey } from "../src/normalize.js";

describe("normalizePath", () => {
  it("converts OpenAPI {param} segments to :param", () => {
    expect(normalizePath("/users/{id}")).toBe("/users/:id");
  });

  it("leaves Express :param segments as-is", () => {
    expect(normalizePath("/users/:id")).toBe("/users/:id");
  });

  it("handles multiple params in one path", () => {
    expect(normalizePath("/orgs/{orgId}/users/{userId}")).toBe("/orgs/:orgId/users/:userId");
  });

  it("adds a leading slash if missing", () => {
    expect(normalizePath("users")).toBe("/users");
  });

  it("strips a trailing slash except for root", () => {
    expect(normalizePath("/users/")).toBe("/users");
    expect(normalizePath("/")).toBe("/");
  });

  it("normalizes equivalent spec and route paths to the same string", () => {
    expect(normalizePath("/users/{id}")).toBe(normalizePath("/users/:id"));
  });
});

describe("operationKey", () => {
  it("lowercases the method and joins with the path", () => {
    expect(operationKey("GET", "/users")).toBe("get /users");
    expect(operationKey("post", "/users")).toBe("post /users");
  });
});
