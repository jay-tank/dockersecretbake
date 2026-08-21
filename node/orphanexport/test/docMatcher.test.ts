import { describe, expect, it } from "vitest";
import { isDocumented } from "../src/docMatcher.js";

describe("isDocumented", () => {
  it("matches a name in a code span", () => {
    expect(isDocumented("parseConfig", "Call `parseConfig()` to load settings.")).toBe(true);
  });

  it("matches a name inside a fenced code block", () => {
    const md = "```ts\nimport { buildThing } from 'lib';\n```";
    expect(isDocumented("buildThing", md)).toBe(true);
  });

  it("matches a plain-prose mention with boundaries", () => {
    expect(isDocumented("Widget", "The Widget class renders a UI component.")).toBe(true);
  });

  it("does not match when the name is only a substring of a longer prose word", () => {
    expect(isDocumented("Set", "See the Settings page for configuration options.")).toBe(false);
  });

  it("returns false when the name never appears at all", () => {
    expect(isDocumented("totallyUnmentioned", "This README talks about other things.")).toBe(false);
  });

  it("matches at the very start and end of the text (edge boundaries)", () => {
    expect(isDocumented("Start", "Start of the doc.")).toBe(true);
    expect(isDocumented("End", "The doc ends here: End")).toBe(true);
  });

  it("matches a name that is a substring of a longer identifier when inside code (documented OR rule)", () => {
    // "Foo" is a substring of "FooBar" here, inside a code span — the code
    // path is a plain substring match by design, distinct from the
    // boundary-based prose path.
    expect(isDocumented("Foo", "Use `FooBar()` for this.")).toBe(true);
  });

  it("treats underscore and $ as identifier characters, not boundaries", () => {
    expect(isDocumented("value", "some_value_here has no plain boundary match")).toBe(false);
  });
});
