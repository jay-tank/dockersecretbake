# orphanexport — Design Details

## The gap this fills

Every TypeScript/JavaScript library has a public entry point (`index.ts`,
or whatever `main`/`module`/`exports` in `package.json` resolves to) that
exports some set of functions, classes, types, and constants. Over time,
that export surface drifts from the README: something gets exported
during a refactor and forgotten, or a helper is exported "just in case"
and never written up. The code has no bug — it just has zero discoverable
documentation, so no user will ever know it exists.

A web search (August 2026) for existing tooling that flags this specific
gap — comparing a package's *actual exported symbols* against its
*existing hand-written README/docs text* as a CI gate — turned up nothing
that does this:

- **TypeDoc** generates documentation *from* the exports (and their JSDoc
  comments). Its `--requiredToBeDocumented` flag can require that exports
  carry a JSDoc comment, but that checks whether the *source declaration*
  has a comment attached — not whether the symbol is mentioned anywhere
  in a separately hand-written README or docs folder. TypeDoc's own
  `--readme` flag only controls which file becomes the *index page* of
  the generated doc site; it does not cross-reference README prose
  against the export list.
- **`typedoc-plugin-missing-exports`** solves a different, narrower
  problem: types that are *referenced* by an exported API (e.g. a
  parameter type) but not *exported* themselves, so TypeDoc has nowhere
  to link them. It has nothing to do with README coverage of exports that
  *are* exported.
- **API Extractor** generates a canonical `.d.ts` rollup and an API
  report for reviewing intentional public-API changes across releases.
  Its `ae-undocumented` message (off by default) flags an export that has
  no TSDoc comment directly above its declaration in source — again, a
  check against the *source code*, not against a separate README/docs
  file's prose. API Extractor has no concept of "is this name mentioned
  in README.md" at all; it operates purely on the `.d.ts`/TSDoc layer.
  (Source: rushstack/api-extractor docs and README, api-extractor.com.)
- General blog/tooling content on "API surface" and "public API
  documentation" is either about generating docs from code (the above
  tools) or about managing breaking-change contracts — not about
  detecting README/docs prose gaps against the real export list.

So the concrete, verified differentiation: **TypeDoc and API Extractor
tell you whether an export has an inline code comment. `orphanexport`
tells you whether a human ever wrote its name down in the README a real
user would actually read.** An export can have a perfect TSDoc comment
and still never appear in the README a new adopter skims before deciding
whether the library can do what they need — that's exactly the gap
`orphanexport` targets, and it is orthogonal to (and can run alongside)
either of those tools.

## Scope (v0.1)

- Reads exactly one entry point file, given explicitly on the command
  line (no automatic `package.json` `main`/`module`/`exports` resolution
  in v0.1 — you point `orphanexport` at the file directly, the same way
  you'd point `tsc` at it).
- Documentation scope defaults to `README.md` only, resolved from the
  nearest ancestor directory of the entry point that contains a
  `package.json` (its "package root"). `--readme <path>` overrides that
  file explicitly. `--docs-dir <dir>` additionally scans every `.md` file
  recursively under the given directory. This is a deliberately narrow
  default — most libraries put their primary documentation in the
  README, and expanding scope is opt-in via `--docs-dir` rather than
  automatic, so a stray unrelated `.md` file elsewhere in the repo can't
  silently mask a real gap.
- Export enumeration uses `ts-morph`'s `getExportedDeclarations()` on the
  parsed entry point source file, which already resolves `export { a, b}`
  re-export lists and re-exports from `export * from` chains down to
  their underlying declarations. Declaration kind is classified via
  `ts-morph`'s `Node.isFunctionDeclaration` / `isClassDeclaration` /
  `isInterfaceDeclaration` / `isTypeAliasDeclaration` / `isEnumDeclaration`
  / `isVariableDeclaration` predicates (the same library and general
  approach used by this workspace's `graphqln1` package, for consistency).
- The default export is special-cased: if it has a declared identifier
  (`export default function myThing() {}`, `export default class Foo {}`),
  that identifier is the name checked against the docs. A fully anonymous
  default export (`export default class {}`, `export default 42`) has no
  identifier to search for, so it is recorded under the literal name
  `"default"` — checking the docs for the literal word "default" is a
  known-weak signal, documented here rather than silently ignored.

## The matching rule, exactly

For an exported symbol named `name`, given the combined documentation
text:

```
documented(name) =
  (name appears as a plain substring anywhere inside a fenced code block
   ``` ... ``` or an inline code span `...`)
  OR
  (name appears anywhere in the full text with a non-alphanumeric,
   non-"_", non-"$" character — or the start/end of the text — on both
   sides)
```

Both checks run against the *raw* markdown text; fenced/inline code
regions are extracted with a plain regex, not a full markdown parser, so
deeply nested or escaped backtick edge cases are not specially handled.

### Why two separate rules instead of one

The "inside code" path is a plain substring match with no boundary
requirement, because an identifier written in backticks or a code fence
is already a strong, deliberate signal that the author means *that
specific symbol* — even if it appears as a substring of a larger
identifier in an example (e.g. `` `FooBar` `` should count as
documentation for an export named `Foo` used as a namespace prefix, or a
class the author renamed in an example without swapping the whole
snippet). The "prose" path requires word boundaries specifically to
avoid a name like `Set` matching inside unrelated prose words like
"Settings" or "Assets" — a substring-only rule applied to free-form
prose would produce far too many false positives to be useful.

### Documented limitations

This is intentionally a purely textual/substring rule, not semantic or
NLP-based matching, and it has two known failure modes:

- **False negatives**: a symbol described only in prose without ever
  naming it literally — "the main parsing function" instead of
  `` `parse` `` — is flagged as undocumented even though a careful human
  reader might consider the concept covered. `orphanexport` cannot detect
  intent, only literal name occurrence.
- **False positives**: an export whose name happens to be a common
  English word (`config`, `Result`, `run`) can match a coincidental,
  unrelated prose mention of that word. The boundary requirement narrows
  this (it will not match inside "reconfigure" or "results") but does not
  eliminate a genuinely coincidental whole-word match ("the run took
  three minutes" would count as documenting an export literally named
  `run`). This is why OE001 defaults to a non-blocking warning: it is a
  coverage signal to review, not a guaranteed-correct verdict.

## Findings

- **OE001** (warning): an exported symbol from the entry point has zero
  matches (by the rule above) anywhere in the scanned documentation text.
  Non-blocking by default because an undocumented export is a coverage
  gap, not a correctness bug — `--strict` promotes it to a failing exit
  code once a project wants to enforce full coverage in CI.

## Exit codes

- `0` — clean run, or findings exist but `--strict` was not passed
- `1` — OE001 findings exist and `--strict` was passed
- `2` — usage error: entry point file missing, or `ts-morph` failed to
  parse it

## Non-goals (v0.1)

- No automatic `package.json` `main`/`module`/`exports` resolution to
  find the entry point — pass the file path explicitly.
- No semantic understanding of prose ("the thing that adds numbers"
  documenting an export named `add`).
- No cross-file export tracing beyond what `ts-morph`'s
  `getExportedDeclarations()` already resolves at the given entry point.
