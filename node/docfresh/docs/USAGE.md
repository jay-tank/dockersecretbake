# docfresh — usage

## CLI

```bash
npx docfresh [docsPath] [--package <path>]
```

- `docsPath` — path to the markdown file to check (default: `README.md`)
- `-p, --package <path>` — path to `package.json` to cross-reference (default: `package.json`)
- `-h, --help` — show help

Exit codes: `0` clean, `1` stale references found, `2` input error.

Example, from a project root with a stale `npm run deploy` reference in its
README:

```bash
$ npx docfresh
docfresh: found 2 stale reference(s) in README.md

  README.md:7  Docs reference `npm run deploy`, but "deploy" is not defined in package.json's "scripts".
  README.md:11  Docs reference `npm run format`, but "format" is not defined in package.json's "scripts".
```

Wire it into CI:

```yaml
- name: Check docs freshness
  run: npx docfresh
```

## Programmatic API

```typescript
import { checkDocs } from "docfresh";

const violations = checkDocs(readmeContent, packageJsonObject);
```

`checkDocs(docsContent, packageJson, options?)` runs the npm-script
staleness rule (always) and the env-var staleness rule (only if
`options.validEnvVars` is supplied), returning a `Violation[]` sorted by
line number.

### Options

```typescript
interface CheckDocsOptions {
  /** Extra script names to treat as valid beyond package.json's `scripts`. */
  extraValidScripts?: string[];
  /** Env vars actually used by the codebase; enables the env-var rule. */
  validEnvVars?: string[];
}
```

### Running a single rule directly

```typescript
import { checkStaleNpmScripts, checkStaleEnvVars } from "docfresh";

checkStaleNpmScripts(docsContent, packageJson);
checkStaleEnvVars(docsContent, { validEnvVars: ["DATABASE_URL", "API_KEY"] });
```

### Violation shape

```typescript
interface Violation {
  rule: "stale-npm-script" | "stale-env-var";
  message: string;
  reference: string; // the stale script name or env var name
  line: number;       // 1-based line number in the docs file
}
```

## What counts as a reference

Both rules only look inside **code-formatted text** — fenced code blocks
(```` ``` ```` / `~~~`) and inline code spans (`` `...` ``). Plain prose
mentions (e.g. "you can npm run any script you like") are intentionally
ignored to keep the false-positive rate low. This means a doc has to
actually show the instruction as code for docfresh to check it — which is
exactly the case that misleads a new contributor who copy-pastes it.
