# logredact

[![CI](https://github.com/jay-tank/logredact/actions/workflows/ci.yml/badge.svg)](https://github.com/jay-tank/logredact/actions/workflows/ci.yml)
[![Maven Central](https://img.shields.io/maven-central/v/io.github.jaytank/logredact.svg?label=Maven%20Central)](https://search.maven.org/artifact/io.github.jaytank/logredact)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A static analysis CLI that scans Java source for log statements passing
sensitive-looking data — passwords, API keys/secrets, SSNs, card numbers,
emails, phone numbers, addresses, and more — without redaction.

Accidental PII/secrets-in-logs is a routine, real compliance failure (a
regular finding in GDPR/PCI-DSS audits and post-incident reviews), yet no
dedicated, zero-config static CLI ships a batteries-included ruleset for it.
Secret-scanners (gitleaks, TruffleHog, Whispers) look for hardcoded secret
*values* in code/history; generic SAST platforms (Semgrep, SonarQube) give
you a rule-authoring framework where you *could* write this rule, but ship
none out of the box. `logredact` is that missing, dedicated tool. See
[DETAILS.md](DETAILS.md) for the full gap analysis.

## Quick start

```bash
mvn -q package -DskipTests
java -jar target/logredact.jar src/main/java
```

```
src/main/java/com/example/LoginService.java:42: [BLOCKER] LR001 Log call argument 'password' looks like a sensitive field ('password' pattern) and is not wrapped in a recognized redaction call.
src/main/java/com/example/BillingService.java:18: [WARNING] LR002 Log call passes whole object 'user' of type 'User' which has sensitive-looking field(s) [cardNumber, cvv]; its toString() may leak them.

logredact: scanned 214 file(s), 1 blocker(s) (LR001), 1 warning(s) (LR002)
```

Exit code is `1` when any `LR001` blocker is found (or, with `--strict`,
when any `LR002` warning is found), `0` otherwise — wire it straight into CI.

## What it detects

- **Log call shapes**: SLF4J / Log4j2 (`log.info(...)`, `logger.debug(...)`,
  `LOG.error(...)` — any receiver whose declared type resolves to `Logger`,
  or, when that can't be resolved, the conventional `log`/`logger` field
  name), `System.out.println` / `System.err.println` / `printf`, and
  `java.util.logging.Logger` (`log`, `info`, `warning`, `severe`, ...).
- **LR001 (blocker)**: a log argument is a bare identifier, field access
  (`user.password`), or no-arg getter (`user.getPassword()`) whose name
  matches a sensitive pattern, with no recognized redaction wrapper around
  it.
- **LR002 (warning)**: a log argument is a whole object (`log.info("user:
  {}", user)`) whose declared class has one or more sensitive-looking
  fields. Lower confidence than LR001 because the object's `toString()`
  may or may not actually include that field — off by default in CI unless
  you pass `--strict`.

## Built-in sensitive field patterns

`password`, `passwd`, `pwd`, `ssn`, `socialsecurity`, `creditcard`,
`cardnumber`, `cvv`, `cvc`, `apikey`, `secret`, `token`, `authorization`,
`authtoken`, `email`, `phone`, `dob`, `dateofbirth`, `address`,
`bankaccount`, `iban`, `routingnumber`.

Matching is case-insensitive and ignores `_`/`-` separators, so `api_key`,
`apiKey`, and `API-KEY` all match. The full, editable list lives in
[`src/main/resources/logredact-default-patterns.yaml`](src/main/resources/logredact-default-patterns.yaml).
Extend it with your own YAML via `--config` — see
[docs/USAGE.md](docs/USAGE.md).

## The redaction escape hatch

Wrapping a sensitive argument in a call recognized as a redaction helper
suppresses the finding: any method name containing `mask`, `redact`,
`sanitize`, `obfuscate`, `anonymize`, or ending in `Masked`/`Redacted`.

```java
log.info("card on file: {}", mask(user.getCardNumber())); // not flagged
```

## Limitations — read before relying on this

`logredact` is a structural/lexical static check over the AST shape of log
call arguments, **not a dataflow analysis**. It does not trace a sensitive
value through several variable reassignments, across method-call
boundaries, through collections/streams, or through types declared outside
the files you point it at. See [DETAILS.md](DETAILS.md) for the full
honest breakdown of false positives/negatives.

## License

MIT
