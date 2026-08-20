package io.github.jaytank.logredact;

import com.github.javaparser.ast.CompilationUnit;
import com.github.javaparser.ast.body.EnumDeclaration;
import com.github.javaparser.ast.body.FieldDeclaration;
import com.github.javaparser.ast.body.RecordDeclaration;
import com.github.javaparser.ast.body.TypeDeclaration;
import com.github.javaparser.ast.body.VariableDeclarator;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/**
 * Maps a simple class/record/enum name (as declared anywhere across the
 * scanned source tree) to the names of its fields (and, for records, its
 * components). Used for LR002: "a whole object with sensitive fields was
 * passed to a log call".
 *
 * Limitation: this only knows about types declared in the files actually
 * passed to the scan. Types from external jars/libraries are not resolved,
 * so LR002 will not fire for e.g. a third-party DTO class.
 */
public final class ClassFieldRegistry {

    private final Map<String, List<String>> fieldsBySimpleName = new HashMap<>();

    public void index(CompilationUnit cu) {
        cu.findAll(TypeDeclaration.class).forEach(this::indexType);
    }

    private void indexType(TypeDeclaration<?> type) {
        List<String> fields = fieldsBySimpleName.computeIfAbsent(type.getNameAsString(), k -> new ArrayList<>());
        for (FieldDeclaration fd : type.getFields()) {
            for (VariableDeclarator vd : fd.getVariables()) {
                fields.add(vd.getNameAsString());
            }
        }
        if (type instanceof RecordDeclaration record) {
            record.getParameters().forEach(p -> fields.add(p.getNameAsString()));
        }
        if (type instanceof EnumDeclaration) {
            // enum constants aren't sensitive-data carriers themselves; fields already captured above.
        }
    }

    /** Returns the sensitive field names declared on the given simple type name, or empty if unknown/none. */
    public List<String> sensitiveFieldsOf(String simpleTypeName, SensitiveFieldMatcher matcher) {
        List<String> fields = fieldsBySimpleName.get(simpleTypeName);
        if (fields == null) {
            return List.of();
        }
        List<String> hits = new ArrayList<>();
        for (String f : fields) {
            if (matcher.matchSensitive(f) != null) {
                hits.add(f);
            }
        }
        return hits;
    }

    public boolean knowsType(String simpleTypeName) {
        return fieldsBySimpleName.containsKey(simpleTypeName);
    }
}
