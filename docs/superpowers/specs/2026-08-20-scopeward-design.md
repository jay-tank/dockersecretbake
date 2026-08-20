# scopeward — Design Spec

**Date:** 2026-08-20
**Status:** Approved by Jay (autonomous finalization), pending implementation plan

## Problem

Java's structured concurrency (`StructuredTaskScope`, JDK 21+ preview,
finalizing around JDK 26/27) promises that subtask failure propagates
cleanly and sibling subtasks get cancelled — but this promise is easy to
violate silently (a subtask outliving the scope, a failure not surfaced
through `join()`/`throwIfFailed()`) and hard to test deterministically,
since the natural failure modes are timing-dependent races. Verified via
research: no existing tool (GitHub topics `structured-concurrency`/
`loom-testing`, Maven Central direct query) provides deterministic
fork-join-cancel interleaving or contract assertions for structured
concurrency specifically — existing tools either test JVM memory-model
linearizability at a much lower level (jcstress, Lincheck) or run tests
*on* virtual threads without touching this contract at all
(`junit5-looming`).

## Goal

Ship `scopeward` v0.1, a JUnit 5 extension + small DSL that lets a test
declare a `StructuredTaskScope`-based unit under test, inject a controlled
failure into a named subtask at a specific fork point, and deterministically
assert the resulting cancellation/failure-propagation behavior — without
relying on real timing races.

## Scope (v0.1)

**In scope:**
- A `ScopewardExtension` JUnit 5 extension providing test lifecycle hooks.
- A small builder DSL to declare subtasks by name, wrap them with
  instrumentation (latches/barriers keyed to fork order) so a test can
  force a specific subtask to fail at a specific point deterministically.
- Assertions for the three concrete contracts identified during research:
  1. **Sibling cancellation**: when subtask A fails, sibling subtask B
     receives an interrupt/cancellation signal before the scope's
     `close()` returns.
  2. **Failure surfacing**: the scope's `join()`/`throwIfFailed()` (or
     equivalent) surfaces the expected exception from the failing subtask.
  3. **No thread leakage**: no subtask thread is still running after
     `close()` returns.

**Explicitly out of scope for v0.1** (deferred, not silently missing):
- Testing custom `Joiner` implementations beyond the JDK's built-in
  shutdown-on-failure/shutdown-on-success policies.
- Any real-timing/race-based fault injection — v0.1 is deliberately
  deterministic-only (that's the differentiator: repeatable, non-flaky
  contract tests for something otherwise hard to unit test).
- Non-JUnit-5 test frameworks.

## API sketch

```java
@ExtendWith(ScopewardExtension.class)
class MyServiceTest {

  @Test
  void siblingIsCancelledOnFailure(Scopeward scopeward) {
    scopeward.scenario()
        .subtask("a", () -> { throw new RuntimeException("boom"); })
        .subtask("b", scopeward.interruptible(() -> Thread.sleep(10_000)))
        .expectFailurePropagates(RuntimeException.class)
        .expectCancelled("b")
        .expectNoThreadLeakAfterClose()
        .run(scope -> {
          scope.fork(scopeward.task("a"));
          scope.fork(scopeward.task("b"));
          scope.join();
          scope.throwIfFailed();
        });
  }
}
```

(Exact fluent-API shape to be finalized during implementation — this is
illustrative of the deterministic-scenario-then-assert pattern, not a
locked contract.)

## Architecture

- `Scopeward.java` — the test-scoped fixture object injected by the
  extension (subtask registration, instrumentation wiring).
- `ScopewardExtension.java` — the JUnit 5 `ParameterResolver`/lifecycle
  extension.
- `internal/Instrumentation.java` — the latch/barrier machinery that makes
  fork-order and failure-timing deterministic instead of racy.
- `internal/Assertions.java` — the three v0.1 contract assertions.

## Testing

Since this library's whole job is testing concurrency, its own test suite
must itself be deterministic (no sleep-based flakiness) — validate the
instrumentation layer's ordering guarantees directly with JUnit 5, plus
example scenario tests demonstrating each of the three v0.1 assertions
against real `StructuredTaskScope` usage (both the passing case and the
intentionally-broken case, to prove the assertions actually catch
violations, not just pass trivially).

## Package identity

- **Name:** `scopeward` (verified free on Maven Central — zero hits for any
  related group/artifact — and under `jay-tank` on GitHub at design time,
  alongside `loomcheck`/`faultscope`).
- **Ecosystem:** Java / Maven Central.
- **License:** MIT.
- **Local path:** `packages/java/scopeward/`.
- **Requires:** JDK 21+ (structured concurrency preview feature).
