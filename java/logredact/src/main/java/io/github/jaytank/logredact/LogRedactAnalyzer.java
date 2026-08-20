package io.github.jaytank.logredact;

import com.github.javaparser.ast.CompilationUnit;
import com.github.javaparser.ast.Node;
import com.github.javaparser.ast.expr.BinaryExpr;
import com.github.javaparser.ast.expr.EnclosedExpr;
import com.github.javaparser.ast.expr.Expression;
import com.github.javaparser.ast.expr.FieldAccessExpr;
import com.github.javaparser.ast.expr.MethodCallExpr;
import com.github.javaparser.ast.expr.NameExpr;
import com.github.javaparser.ast.expr.StringLiteralExpr;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import java.util.Optional;

/**
 * Walks every logging call in a compilation unit and, for each argument,
 * decides whether it looks like a direct sensitive-field leak (LR001) or a
 * whole-object argument whose type carries sensitive fields (LR002).
 *
 * This is a structural/lexical check, not a dataflow analysis: it reasons
 * about the argument expression's shape and the identifier names involved,
 * not about the actual runtime values. See DETAILS.md for what this misses.
 */
public final class LogRedactAnalyzer {

    private final SensitiveFieldMatcher matcher;
    private final ClassFieldRegistry registry;

    public LogRedactAnalyzer(SensitiveFieldMatcher matcher, ClassFieldRegistry registry) {
        this.matcher = matcher;
        this.registry = registry;
    }

    public List<Finding> analyze(CompilationUnit cu, String fileName) {
        List<Finding> findings = new ArrayList<>();
        cu.findAll(MethodCallExpr.class).forEach(call -> {
            if (!LoggingCallDetector.isLoggingCall(call)) {
                return;
            }
            for (Expression arg : call.getArguments()) {
                inspectArgument(arg, call, fileName, findings);
            }
        });
        return findings;
    }

    private void inspectArgument(Expression arg, MethodCallExpr enclosingCall, String fileName, List<Finding> findings) {
        Expression expr = unwrapParens(arg);

        if (expr instanceof StringLiteralExpr) {
            return; // format string / literal message text, not a variable leak
        }

        if (expr instanceof BinaryExpr binary && binary.getOperator() == BinaryExpr.Operator.PLUS) {
            inspectArgument(binary.getLeft(), enclosingCall, fileName, findings);
            inspectArgument(binary.getRight(), enclosingCall, fileName, findings);
            return;
        }

        if (expr instanceof MethodCallExpr methodCall) {
            if (matcher.isRedactionWrapperCall(methodCall.getNameAsString())) {
                return; // explicitly redacted/masked/sanitized — the documented escape hatch
            }
            String getterField = asGetterFieldName(methodCall.getNameAsString());
            if (getterField != null && methodCall.getArguments().isEmpty()) {
                String pattern = matcher.matchSensitive(getterField);
                if (pattern != null) {
                    findings.add(lr001(fileName, methodCall, describe(methodCall), pattern));
                }
            }
            return; // other method calls: not enough signal in v0.1, skip to avoid false positives
        }

        if (expr instanceof FieldAccessExpr fieldAccess) {
            String pattern = matcher.matchSensitive(fieldAccess.getNameAsString());
            if (pattern != null) {
                findings.add(lr001(fileName, fieldAccess, describe(fieldAccess), pattern));
            }
            return;
        }

        if (expr instanceof NameExpr nameExpr) {
            String name = nameExpr.getNameAsString();
            String pattern = matcher.matchSensitive(name);
            if (pattern != null) {
                findings.add(lr001(fileName, nameExpr, name, pattern));
                return;
            }
            // Not sensitive by name itself — check LR002: is it a whole object of a
            // known type that carries sensitive fields?
            Optional<String> declaredType = TypeResolver.resolveDeclaredTypeSimpleName(name, nameExpr);
            declaredType.ifPresent(typeName -> {
                List<String> sensitiveFields = registry.sensitiveFieldsOf(typeName, matcher);
                if (!sensitiveFields.isEmpty()) {
                    findings.add(lr002(fileName, nameExpr, name, typeName, sensitiveFields));
                }
            });
        }
        // Literals, `this`, object creation, casts, etc: no actionable signal in v0.1.
    }

    private static Expression unwrapParens(Expression expr) {
        Expression current = expr;
        while (current instanceof EnclosedExpr enclosed) {
            current = enclosed.getInner();
        }
        return current;
    }

    private static String asGetterFieldName(String methodName) {
        if (methodName.startsWith("get") && methodName.length() > 3 && Character.isUpperCase(methodName.charAt(3))) {
            return decapitalize(methodName.substring(3));
        }
        if (methodName.startsWith("is") && methodName.length() > 2 && Character.isUpperCase(methodName.charAt(2))) {
            return decapitalize(methodName.substring(2));
        }
        return null;
    }

    private static String decapitalize(String s) {
        if (s.isEmpty()) {
            return s;
        }
        return Character.toLowerCase(s.charAt(0)) + s.substring(1);
    }

    private static String describe(Expression expr) {
        return expr.toString();
    }

    private Finding lr001(String fileName, Node at, String argDescription, String pattern) {
        return new Finding(
                "LR001",
                Finding.Severity.BLOCKER,
                fileName,
                at.getBegin().map(p -> p.line).orElse(-1),
                "Log call argument '" + argDescription + "' looks like a sensitive field ('" + pattern
                        + "' pattern) and is not wrapped in a recognized redaction call.",
                at.toString()
        );
    }

    private Finding lr002(String fileName, Node at, String argName, String typeName, List<String> sensitiveFields) {
        return new Finding(
                "LR002",
                Finding.Severity.WARNING,
                fileName,
                at.getBegin().map(p -> p.line).orElse(-1),
                "Log call passes whole object '" + argName + "' of type '" + typeName
                        + "' which has sensitive-looking field(s) " + sensitiveFields
                        + "; its toString() may leak them.",
                at.toString()
        );
    }
}
