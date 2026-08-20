package io.github.jaytank.logredact;

import com.github.javaparser.ParserConfiguration;
import com.github.javaparser.StaticJavaParser;
import com.github.javaparser.ast.CompilationUnit;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.List;
import java.util.stream.Stream;

/** Discovers and parses every {@code .java} file under the given paths. */
public final class SourceScanner {

    static {
        StaticJavaParser.getConfiguration()
                .setLanguageLevel(ParserConfiguration.LanguageLevel.JAVA_21);
    }

    private SourceScanner() {
    }

    public record ParsedFile(String path, CompilationUnit unit) {
    }

    public static List<ParsedFile> scan(List<Path> roots) throws IOException {
        List<Path> javaFiles = new ArrayList<>();
        for (Path root : roots) {
            if (Files.isDirectory(root)) {
                try (Stream<Path> walk = Files.walk(root)) {
                    walk.filter(p -> Files.isRegularFile(p) && p.toString().endsWith(".java"))
                            .forEach(javaFiles::add);
                }
            } else if (Files.isRegularFile(root) && root.toString().endsWith(".java")) {
                javaFiles.add(root);
            }
        }

        List<ParsedFile> parsed = new ArrayList<>();
        for (Path file : javaFiles) {
            try {
                CompilationUnit cu = StaticJavaParser.parse(file);
                parsed.add(new ParsedFile(file.toString(), cu));
            } catch (Exception e) {
                System.err.println("logredact: skipping unparsable file " + file + ": " + e.getMessage());
            }
        }
        return parsed;
    }
}
