package io.github.jaytank.logredact;

import java.util.List;

/** Minimal, dependency-free JSON serialization for the findings report. */
final class JsonWriter {

    private JsonWriter() {
    }

    static String write(List<Finding> findings, boolean strict) {
        StringBuilder sb = new StringBuilder();
        sb.append("{\n");
        sb.append("  \"findings\": [\n");
        for (int i = 0; i < findings.size(); i++) {
            Finding f = findings.get(i);
            sb.append("    {\n");
            sb.append("      \"ruleId\": ").append(quote(f.ruleId())).append(",\n");
            sb.append("      \"severity\": ").append(quote(f.severity().name())).append(",\n");
            sb.append("      \"file\": ").append(quote(f.file())).append(",\n");
            sb.append("      \"line\": ").append(f.line()).append(",\n");
            sb.append("      \"message\": ").append(quote(f.message())).append(",\n");
            sb.append("      \"snippet\": ").append(quote(f.snippet())).append("\n");
            sb.append("    }").append(i == findings.size() - 1 ? "\n" : ",\n");
        }
        sb.append("  ],\n");
        long blockers = findings.stream().filter(f -> f.severity() == Finding.Severity.BLOCKER).count();
        long warnings = findings.stream().filter(f -> f.severity() == Finding.Severity.WARNING).count();
        boolean failed = blockers > 0 || (strict && warnings > 0);
        sb.append("  \"summary\": {\n");
        sb.append("    \"blockers\": ").append(blockers).append(",\n");
        sb.append("    \"warnings\": ").append(warnings).append(",\n");
        sb.append("    \"strict\": ").append(strict).append(",\n");
        sb.append("    \"failed\": ").append(failed).append("\n");
        sb.append("  }\n");
        sb.append("}\n");
        return sb.toString();
    }

    private static String quote(String s) {
        StringBuilder out = new StringBuilder("\"");
        for (char c : s.toCharArray()) {
            switch (c) {
                case '"' -> out.append("\\\"");
                case '\\' -> out.append("\\\\");
                case '\n' -> out.append("\\n");
                case '\r' -> out.append("\\r");
                case '\t' -> out.append("\\t");
                default -> {
                    if (c < 0x20) {
                        out.append(String.format("\\u%04x", (int) c));
                    } else {
                        out.append(c);
                    }
                }
            }
        }
        out.append("\"");
        return out.toString();
    }
}
