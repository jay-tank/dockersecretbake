package io.github.jaytank.logredact;

/**
 * A single detected issue: a log call that (possibly) leaks a sensitive
 * field, identified by rule id, severity, file location, and a
 * human-readable message.
 */
public record Finding(
        String ruleId,
        Severity severity,
        String file,
        int line,
        String message,
        String snippet
) {
    public enum Severity {
        BLOCKER,
        WARNING
    }
}
