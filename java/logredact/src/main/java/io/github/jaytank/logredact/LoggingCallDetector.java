package io.github.jaytank.logredact;

import com.github.javaparser.ast.expr.Expression;
import com.github.javaparser.ast.expr.FieldAccessExpr;
import com.github.javaparser.ast.expr.MethodCallExpr;
import com.github.javaparser.ast.expr.NameExpr;

import java.util.Locale;
import java.util.Optional;
import java.util.Set;

/**
 * Recognizes the logging-call shapes in scope for v0.1: SLF4J / Log4j2
 * style loggers (any receiver whose declared type resolves to {@code Logger}
 * or, failing resolution, is conventionally named log/logger/LOG/LOGGER),
 * {@code System.out}/{@code System.err} print methods, and
 * {@code java.util.logging.Logger} (which uses the same method-name set).
 */
public final class LoggingCallDetector {

    private static final Set<String> LOGGER_METHOD_NAMES = Set.of(
            "trace", "debug", "info", "warn", "warning", "error", "fatal", "log",
            "severe", "fine", "finer", "finest", "config"
    );

    private static final Set<String> PRINT_METHOD_NAMES = Set.of("println", "print", "printf");

    private LoggingCallDetector() {
    }

    public static boolean isLoggingCall(MethodCallExpr call) {
        return isSystemPrint(call) || isLoggerCall(call);
    }

    private static boolean isSystemPrint(MethodCallExpr call) {
        if (!PRINT_METHOD_NAMES.contains(call.getNameAsString())) {
            return false;
        }
        Optional<Expression> scope = call.getScope();
        if (scope.isEmpty() || !(scope.get() instanceof FieldAccessExpr fieldAccess)) {
            return false;
        }
        if (!(fieldAccess.getName().asString().equals("out") || fieldAccess.getName().asString().equals("err"))) {
            return false;
        }
        return fieldAccess.getScope() instanceof NameExpr systemName
                && systemName.getNameAsString().equals("System");
    }

    private static boolean isLoggerCall(MethodCallExpr call) {
        String methodName = call.getNameAsString().toLowerCase(Locale.ROOT);
        if (!LOGGER_METHOD_NAMES.contains(methodName)) {
            return false;
        }
        Optional<Expression> scopeOpt = call.getScope();
        if (scopeOpt.isEmpty()) {
            return false;
        }
        Expression scope = scopeOpt.get();
        String receiverName;
        if (scope instanceof NameExpr nameExpr) {
            receiverName = nameExpr.getNameAsString();
        } else if (scope instanceof FieldAccessExpr fieldAccess) {
            receiverName = fieldAccess.getNameAsString();
        } else {
            return false;
        }

        Optional<String> declaredType = TypeResolver.resolveDeclaredTypeSimpleName(receiverName, call);
        if (declaredType.isPresent()) {
            return declaredType.get().equals("Logger");
        }

        // Fallback heuristic when the receiver's declaration wasn't found in the
        // scanned sources (e.g. inherited/static-imported field): trust the
        // conventional naming used almost universally for logger fields.
        String lower = receiverName.toLowerCase(Locale.ROOT);
        return lower.equals("log") || lower.equals("logger");
    }
}
