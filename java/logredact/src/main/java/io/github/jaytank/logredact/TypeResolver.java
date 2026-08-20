package io.github.jaytank.logredact;

import com.github.javaparser.ast.Node;
import com.github.javaparser.ast.body.BodyDeclaration;
import com.github.javaparser.ast.body.FieldDeclaration;
import com.github.javaparser.ast.body.Parameter;
import com.github.javaparser.ast.body.TypeDeclaration;
import com.github.javaparser.ast.body.VariableDeclarator;
import com.github.javaparser.ast.expr.LambdaExpr;
import com.github.javaparser.ast.stmt.CatchClause;
import com.github.javaparser.ast.type.Type;

import java.util.Optional;

/**
 * Lightweight, non-symbol-solver type resolution: walks the AST lexically
 * from a usage site outward (enclosing method/constructor/lambda parameters,
 * local variable declarations in the same body, then enclosing class fields,
 * including outer classes) to guess the declared type of a plain identifier.
 *
 * This is deliberately structural, not a full dataflow/symbol-table
 * resolution: it does not follow imports to resolve types declared in other
 * compilation units that were not part of this scan, does not handle
 * shadowing/scoping precisely (e.g. two locals with the same name in
 * different blocks of the same method), and does not track reassignment.
 * See DETAILS.md for the documented false-negative/false-positive tradeoffs
 * this implies.
 */
public final class TypeResolver {

    private TypeResolver() {
    }

    /** Returns the simple name (generics/array suffix stripped) of the declared type of {@code identifierName}, if found. */
    public static Optional<String> resolveDeclaredTypeSimpleName(String identifierName, Node usageSite) {
        // 1. Catch-clause / lambda parameters, and method/constructor parameters, on any enclosing scope.
        Optional<String> fromParam = usageSite.findAncestor(CatchClause.class)
                .filter(cc -> cc.getParameter().getNameAsString().equals(identifierName))
                .map(cc -> simpleName(cc.getParameter().getType()));
        if (fromParam.isPresent()) {
            return fromParam;
        }

        for (LambdaExpr lambda : usageSite.findAncestor(LambdaExpr.class).stream().toList()) {
            for (Parameter p : lambda.getParameters()) {
                if (p.getNameAsString().equals(identifierName) && !p.getType().isUnknownType()) {
                    return Optional.of(simpleName(p.getType()));
                }
            }
        }

        Optional<BodyDeclaration> enclosingMethodOrCtor = usageSite.findAncestor(BodyDeclaration.class);
        if (enclosingMethodOrCtor.isPresent()) {
            BodyDeclaration<?> decl = enclosingMethodOrCtor.get();
            // Parameters
            for (Parameter p : decl.findAll(Parameter.class)) {
                // findAll on the declaration itself includes only params physically inside it (correct for methods/ctors).
                if (p.getNameAsString().equals(identifierName)) {
                    return Optional.of(simpleName(p.getType()));
                }
            }
            // Local variable declarations within the same method/constructor body.
            for (VariableDeclarator vd : decl.findAll(VariableDeclarator.class)) {
                if (vd.getNameAsString().equals(identifierName)) {
                    return Optional.of(simpleName(vd.getType()));
                }
            }
        }

        // 2. Enclosing class (and outer classes) fields.
        for (TypeDeclaration<?> type : usageSite.findAncestor(TypeDeclaration.class).stream().toList()) {
            Optional<String> fromField = fieldTypeIn(type, identifierName);
            if (fromField.isPresent()) {
                return fromField;
            }
        }
        Node current = usageSite;
        while (current.getParentNode().isPresent()) {
            current = current.getParentNode().get();
            if (current instanceof TypeDeclaration<?> type) {
                Optional<String> fromField = fieldTypeIn(type, identifierName);
                if (fromField.isPresent()) {
                    return fromField;
                }
            }
        }

        return Optional.empty();
    }

    private static Optional<String> fieldTypeIn(TypeDeclaration<?> type, String identifierName) {
        for (FieldDeclaration fd : type.getFields()) {
            for (VariableDeclarator vd : fd.getVariables()) {
                if (vd.getNameAsString().equals(identifierName)) {
                    return Optional.of(simpleName(vd.getType()));
                }
            }
        }
        return Optional.empty();
    }

    private static String simpleName(Type type) {
        String desc = type.asString();
        // strip generics
        int lt = desc.indexOf('<');
        if (lt >= 0) {
            desc = desc.substring(0, lt);
        }
        // strip array suffix
        desc = desc.replace("[]", "");
        // strip package qualification
        int lastDot = desc.lastIndexOf('.');
        if (lastDot >= 0) {
            desc = desc.substring(lastDot + 1);
        }
        return desc.trim();
    }
}
