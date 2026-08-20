package io.github.jaytank.logredact;

import com.github.javaparser.ast.CompilationUnit;

import java.io.IOException;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.List;

/**
 * CLI entry point.
 *
 * <pre>
 *   logredact [options] &lt;path...&gt;
 *
 *   --json           emit machine-readable JSON instead of text
 *   --strict         also fail (exit 1) when LR002 warnings are present
 *   --config &lt;file&gt;  additional YAML file whose patterns are added to the built-in list
 *   --help           print usage and exit 0
 * </pre>
 *
 * Exit codes: 0 = clean (or only LR002 without --strict), 1 = LR001 present
 * (or LR002 present with --strict), 2 = usage/IO error.
 */
public final class Main {

    private Main() {
    }

    public static void main(String[] args) {
        System.exit(run(args));
    }

    static int run(String[] args) {
        boolean json = false;
        boolean strict = false;
        String configFile = null;
        List<String> paths = new ArrayList<>();

        for (int i = 0; i < args.length; i++) {
            String a = args[i];
            switch (a) {
                case "--json" -> json = true;
                case "--strict" -> strict = true;
                case "--help", "-h" -> {
                    printUsage();
                    return 0;
                }
                case "--config" -> {
                    if (i + 1 >= args.length) {
                        System.err.println("logredact: --config requires a file argument");
                        return 2;
                    }
                    configFile = args[++i];
                }
                default -> paths.add(a);
            }
        }

        if (paths.isEmpty()) {
            printUsage();
            return 2;
        }

        SensitiveFieldMatcher matcher = SensitiveFieldMatcher.loadDefault();
        if (configFile != null) {
            try {
                matcher = matcher.withUserConfig(Path.of(configFile));
            } catch (RuntimeException e) {
                System.err.println("logredact: " + e.getMessage());
                return 2;
            }
        }

        List<Path> roots = paths.stream().map(Path::of).toList();
        List<SourceScanner.ParsedFile> files;
        try {
            files = SourceScanner.scan(roots);
        } catch (IOException e) {
            System.err.println("logredact: failed to scan paths: " + e.getMessage());
            return 2;
        }

        ClassFieldRegistry registry = new ClassFieldRegistry();
        for (SourceScanner.ParsedFile pf : files) {
            registry.index(pf.unit());
        }

        LogRedactAnalyzer analyzer = new LogRedactAnalyzer(matcher, registry);
        List<Finding> findings = new ArrayList<>();
        for (SourceScanner.ParsedFile pf : files) {
            CompilationUnit unit = pf.unit();
            findings.addAll(analyzer.analyze(unit, pf.path()));
        }
        findings.sort((a, b) -> {
            int byFile = a.file().compareTo(b.file());
            if (byFile != 0) {
                return byFile;
            }
            return Integer.compare(a.line(), b.line());
        });

        if (json) {
            System.out.println(JsonWriter.write(findings, strict));
        } else {
            printText(findings, files.size(), strict);
        }

        long blockers = findings.stream().filter(f -> f.severity() == Finding.Severity.BLOCKER).count();
        long warnings = findings.stream().filter(f -> f.severity() == Finding.Severity.WARNING).count();
        boolean failed = blockers > 0 || (strict && warnings > 0);
        return failed ? 1 : 0;
    }

    private static void printText(List<Finding> findings, int filesScanned, boolean strict) {
        for (Finding f : findings) {
            System.out.println(f.file() + ":" + f.line() + ": [" + f.severity() + "] " + f.ruleId() + " " + f.message());
        }
        long blockers = findings.stream().filter(f -> f.severity() == Finding.Severity.BLOCKER).count();
        long warnings = findings.stream().filter(f -> f.severity() == Finding.Severity.WARNING).count();
        System.out.println();
        System.out.println("logredact: scanned " + filesScanned + " file(s), "
                + blockers + " blocker(s) (LR001), " + warnings + " warning(s) (LR002)"
                + (strict ? " [--strict: warnings also fail]" : ""));
    }

    private static void printUsage() {
        System.out.println("""
                Usage: logredact [options] <path...>

                Scans Java source files for log statements that pass sensitive-looking
                field names (passwords, tokens, SSNs, PII, ...) without redaction.

                Options:
                  --json            emit machine-readable JSON instead of text
                  --strict          also fail (exit 1) when LR002 warnings are present
                  --config <file>   YAML file whose sensitivePatterns/redactionWrappers/
                                    redactionSuffixes lists are ADDED to the built-in ones
                  --help            show this message

                Exit codes: 0 clean, 1 findings that fail the build, 2 usage/IO error.
                """);
    }
}
