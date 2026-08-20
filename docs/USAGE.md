# logredact — Usage

## Build

```bash
mvn -q package -DskipTests
# -> target/logredact.jar (a self-contained shaded jar, includes JavaParser + SnakeYAML)
```

## Run

```bash
java -jar target/logredact.jar <path> [<path> ...]
```

`<path>` may be a single `.java` file or a directory, scanned recursively.
Pass as many as you like.

```bash
java -jar target/logredact.jar src/main/java
java -jar target/logredact.jar src/main/java src/test/java
java -jar target/logredact.jar src/main/java/com/example/LoginService.java
```

## Options

| Flag              | Effect                                                                                   |
|-------------------|-------------------------------------------------------------------------------------------|
| `--json`          | Emit a JSON report instead of the default human-readable text.                            |
| `--strict`        | Also fail (exit 1) when LR002 (whole-object) warnings are present, not just LR001.         |
| `--config <file>` | Load an additional YAML file whose lists are **added to** the built-in patterns.           |
| `--help`, `-h`    | Print usage and exit 0.                                                                    |

## Exit codes

| Code | Meaning                                                                 |
|------|--------------------------------------------------------------------------|
| `0`  | Clean, or only LR002 warnings present without `--strict`.               |
| `1`  | At least one LR001 blocker found (or an LR002 warning found with `--strict`). |
| `2`  | Usage error (no paths given, bad `--config` path) or an I/O failure while scanning. |

## Text output

```
src/main/java/com/example/LoginService.java:42: [BLOCKER] LR001 Log call argument 'password' looks like a sensitive field ('password' pattern) and is not wrapped in a recognized redaction call.
src/main/java/com/example/BillingService.java:18: [WARNING] LR002 Log call passes whole object 'user' of type 'User' which has sensitive-looking field(s) [cardNumber, cvv]; its toString() may leak them.

logredact: scanned 214 file(s), 1 blocker(s) (LR001), 1 warning(s) (LR002)
```

## JSON output

```bash
java -jar target/logredact.jar --json src/main/java
```

```json
{
  "findings": [
    {
      "ruleId": "LR001",
      "severity": "BLOCKER",
      "file": "src/main/java/com/example/LoginService.java",
      "line": 42,
      "message": "Log call argument 'password' looks like a sensitive field ('password' pattern) and is not wrapped in a recognized redaction call.",
      "snippet": "password"
    }
  ],
  "summary": {
    "blockers": 1,
    "warnings": 1,
    "strict": false,
    "failed": true
  }
}
```

## Extending the sensitive-field patterns

The built-in list is
[`src/main/resources/logredact-default-patterns.yaml`](../src/main/resources/logredact-default-patterns.yaml).
Pass `--config` with your own YAML file in the same shape; its lists are
**added to**, not a replacement for, the built-in ones:

```yaml
# custom-patterns.yaml
sensitivePatterns:
  - employeeid
  - passportnumber

redactionWrappers:
  - scrub

redactionSuffixes:
  - scrubbed
```

```bash
java -jar target/logredact.jar --config custom-patterns.yaml src/main/java
```

## The redaction escape hatch

A log argument that is a call to a method whose name contains `mask`,
`redact`, `sanitize`, `obfuscate`, `anonymize`, or ends in `Masked` /
`Redacted` (or one of your own `--config` additions) is never flagged,
regardless of what's inside it:

```java
log.info("card on file: {}", mask(user.getCardNumber())); // not flagged
log.info("token: {}", token.toRedacted());                // not flagged
```

## CI integration

```yaml
- name: logredact
  run: |
    mvn -q package -DskipTests -f path/to/logredact/pom.xml
    java -jar path/to/logredact/target/logredact.jar src/main/java
```

The non-zero exit code on LR001 findings fails the CI step directly — no
extra scripting needed.

## Example fixtures

See [`examples/leaky`](../examples/leaky) (deliberately triggers LR001 x4
and LR002 x1) and [`examples/clean`](../examples/clean) (passes with 0
findings) for worked, runnable examples of both flagged and unflagged
patterns.
