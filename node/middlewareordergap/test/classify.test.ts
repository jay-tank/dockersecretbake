import { describe, expect, it } from "vitest";
import { classifyMiddlewareArgs } from "../src/classify.js";

describe("classifyMiddlewareArgs", () => {
  it("classifies helmet()", () => {
    expect(classifyMiddlewareArgs(["helmet()"])).toBe("helmet");
  });

  it("classifies cors()", () => {
    expect(classifyMiddlewareArgs(["cors()"])).toBe("cors");
  });

  it("classifies express-rate-limit's rateLimit(...)", () => {
    expect(classifyMiddlewareArgs(["rateLimit({ max: 100 })"])).toBe("rate-limit");
  });

  it("classifies a bare `authenticate` identifier as auth", () => {
    expect(classifyMiddlewareArgs(["authenticate"])).toBe("auth");
  });

  it("classifies `requireAuth` as auth", () => {
    expect(classifyMiddlewareArgs(["requireAuth"])).toBe("auth");
  });

  it("classifies `isAuthenticated` as auth", () => {
    expect(classifyMiddlewareArgs(["isAuthenticated"])).toBe("auth");
  });

  it("classifies `ensureLoggedIn()` as auth", () => {
    expect(classifyMiddlewareArgs(["ensureLoggedIn()"])).toBe("auth");
  });

  it("classifies `passport.authenticate('jwt')` as auth", () => {
    expect(classifyMiddlewareArgs(["passport.authenticate('jwt')"])).toBe("auth");
  });

  it("classifies unrelated middleware like morgan/compression as other", () => {
    expect(classifyMiddlewareArgs(["morgan('combined')"])).toBe("other");
    expect(classifyMiddlewareArgs(["compression()"])).toBe("other");
  });

  it("does not misclassify an unrelated identifier containing 'core' as cors", () => {
    expect(classifyMiddlewareArgs(["coreMiddleware"])).toBe("other");
  });
});
