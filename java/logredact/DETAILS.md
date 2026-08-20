# logredact — Design Details

## The gap: why this needs to exist

Accidental logging of secrets and PII is a well-established, recurring
category of real incident: passwords, tokens, and personal data end up in
application logs, log aggregators, and observability platforms that are far
more widely accessible (and far less access-controlled) than the systems of
record they came from. It shows up repeatedly as a specific finding in
GDPR/PCI-DSS audit checklists and in post-incident writeups across the
industry.

Despite that, there is no dedicated, batteries-included static CLI whose one
job is "find log calls that pass a sensitive-looking field." Confirmed via
research before building this:

- **Secret scanners** (gitleaks, TruffleHog, Whispers, Checkmarx Secrets,
  SonarQube's secrets CLI) look for hardcoded secret *values* in source or
  git history — API key formats, private keys, credentials matching known
  provider patterns. That is a different, valuable, but distinct problem:
  it does not reason about log call sites or variable/field *names* at all,
  so `log.info("token: {}", token)` where `token` came from a config file
  at runtime is invisible to a secret scanner — there is no literal secret
  value in the source to match.
- **Generic SAST platforms** (Semgrep, SonarQube, CodeQL) are
  rule-*authoring* frameworks. A user could absolutely hand-write a Semgrep
  rule like `log.info(..., $VAR)` where `$VAR` matches a name pattern, but
  none of these platforms ship such a rule as part of their default,
  batteries-included ruleset — it's a gap left to each team to fill for
  itself, if they think to.
- Nothing found combines: (a) real Java-call-shape parsing of the common
  logging frameworks' call sites, (b) a documented, editable "sensitive
  field name" ruleset, and (c) a redaction-wrapper escape hatch, as a single
  zero-config CLI.

`logredact` fills exactly that gap for Java, v0.1.

## Architecture

1. **`SourceScanner`** — walks the given paths for `.java` files and parses
   each with JavaParser (`StaticJavaParser`, language level 21). Unparsable
   files are skipped with a warning rather than aborting the whole scan.
2. **`SensitiveFieldMatcher`** — loads the built-in
   `logredact-default-patterns.yaml` from the classpath, and optionally
   merges in a user-supplied `--config` YAML (additive, not a replacement —
   see docs/USAGE.md). Name matching normalizes to lowercase and strips
   `_`/`-` before a substring check.
3. **`ClassFieldRegistry`** — a first pass over every parsed compilation
   unit that indexes every declared class/record/enum's field (and record
   component) names by simple type name. Used only for LR002.
4. **`LoggingCallDetector`** — recognizes the in-scope logging call shapes:
   SLF4J/Log4j2/`java.util.logging` (`Logger`-typed or conventionally
   `log`/`logger`-named receiver, calling `trace/debug/info/warn/error/
   log/fatal/severe/fine*/config`) and `System.out`/`System.err`
   `println`/`print`/`printf`.
5. **`TypeResolver`** — a deliberately lightweight, non-symbol-solver type
   lookup: given an identifier name and its usage site, it walks outward
   through enclosing lambda/catch/method/constructor parameters, local
   `VariableDeclarator`s in the same body, and enclosing class (including
   outer class) fields, returning the first declared type it finds. This is
   lexical/structural, not a real compiler symbol table.
6. **`LogRedactAnalyzer`** — for every detected logging call, inspects each
   argument (flattening `+` string concatenation), and classifies it:
   - a redaction-wrapper method call → skip entirely (the escape hatch);
   - a no-arg getter (`getX()`/`isX()`) whose derived field name matches a
     sensitive pattern → **LR001**;
   - a field access (`obj.password`) whose name matches → **LR001**;
   - a bare identifier whose own name matches → **LR001**;
   - a bare identifier that does *not* match by name, but whose
     `TypeResolver`-resolved declared type is a known class (from
     `ClassFieldRegistry`) carrying sensitive-looking fields → **LR002**;
   - anything else (other method calls, literals, `this`, object creation)
     → no finding; too little signal in v0.1 to avoid false positives.
7. **`Main`** — CLI argument parsing (`--json`, `--strict`, `--config`,
   `--help`), orchestrates the above, and computes the exit code.

## Why LR002 is a warning, not a blocker

Passing a whole object to a log call only leaks a field if that object's
`toString()` actually includes it — many domain objects have hand-written or
generated `toString()` implementations that deliberately omit sensitive
fields, or omit `toString()` overrides entirely (falling back to
`Object.toString()`, which leaks nothing but the class name and identity
hash). `logredact` does not inspect `toString()` implementations in v0.1, so
LR002 is reported as a lower-confidence warning: "this object's type has a
field that looks sensitive; verify its `toString()` doesn't print it." It
does not fail the build by default; `--strict` opts in to treating it as a
build-breaking issue.

## Honest limitations (false positives and false negatives)

This is a structural/lexical static check over argument *shapes* and
identifier *names*, not a dataflow analysis. Concretely, out of scope for
v0.1:

- **Reassignment / laundering**: `String p = user.getPassword(); String
  msg = p; log.info(msg);` is invisible — by the time `msg` reaches the log
  call, its name no longer matches any sensitive pattern, and `logredact`
  does not trace the value backward through assignments.
- **Cross-method dataflow**: if a sensitive value is passed into another
  method and *that* method logs one of its own parameters, `logredact`
  only sees the parameter's own name at the point it's logged. A parameter
  renamed away from a sensitive-sounding name (`processCredential(String
  secretValue)` called as `processCredential(x)` where `x` was itself
  unrelated) is not connected back to its caller.
- **Collections and streams**: `list.forEach(u -> log.info("{}",
  u.getPassword()))` is actually still caught (lambda parameter/field
  access resolution covers this), but deeper cases — a value pulled out of
  a `Map`, pushed through a stream `.map()` pipeline, or reduced — are not
  tracked.
- **External/library types for LR002**: `ClassFieldRegistry` only knows
  about types declared in the files you pass to the scan. A third-party DTO
  from a jar dependency will never trigger LR002 because its fields were
  never indexed.
- **Logger receivers not declared in the scanned files**: if a `Logger`
  field is declared in a superclass or another module not included in this
  scan, `TypeResolver` can't resolve its type; `logredact` falls back to
  trusting the conventional `log`/`logger` field name, which is a
  heuristic, not a guarantee — a variable that happens to be named `log`
  but isn't actually a logger would be (incorrectly) treated as one, and a
  logger field with an unconventional name whose type can't be resolved
  would be (incorrectly) skipped.
- **Non-getter methods and complex expressions**: `log.info("{}",
  buildAuditLine(user))` is not flagged even if `buildAuditLine` internally
  embeds `user.getPassword()`, since `logredact` doesn't look inside called
  methods.
- **String literals containing the value directly** (e.g. a hardcoded test
  password baked into a log message string) are outside logredact's scope
  entirely — that's a secret-scanner's job, not this tool's.

These are documented tradeoffs of a fast, dependency-light, no-build-system-
integration-required static check, not accidental gaps. A team wanting full
interprocedural dataflow tracking should pair `logredact` with a taint-
tracking SAST tool; `logredact`'s value is being immediately useful with
zero configuration for the common, single-call-site case, which is also the
overwhelming majority of real-world log-PII incidents.

## Testing

- `SensitiveFieldMatcherTest` — pattern normalization/matching, redaction
  wrapper recognition, and additive `--config` merging.
- `LogRedactAnalyzerTest` — each finding shape (LR001 via bare identifier,
  getter, field access, string concatenation; LR002 via whole-object
  argument), the redaction escape hatch, and negative cases (non-sensitive
  names/objects, non-logging method calls) verified directly against
  JavaParser ASTs built from inline source strings.
- `MainCliIntegrationTest` — exercises the actual `Main.run(String[])` CLI
  entry point (the same code `java -jar logredact.jar` calls) against the
  real fixtures under `examples/leaky` and `examples/clean`, checking exit
  codes and both text and `--json` output shapes.
- Additionally verified manually end-to-end: `mvn package` to build the
  real shaded jar, then `java -jar target/logredact.jar examples/leaky/...`
  (exit 1, reports 4 LR001 + 1 LR002) and `... examples/clean/...` (exit 0).

## Explicitly out of scope for v0.1

- Non-Java languages.
- Full interprocedural dataflow/taint tracking.
- Inspecting `toString()` implementations to upgrade/downgrade LR002
  confidence.
- Configurable severity levels beyond the LR001/LR002 blocker/warning split.
