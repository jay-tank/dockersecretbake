package io.github.jaytank.logredact;

import org.yaml.snakeyaml.LoaderOptions;
import org.yaml.snakeyaml.Yaml;
import org.yaml.snakeyaml.constructor.SafeConstructor;

import java.io.IOException;
import java.io.InputStream;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Set;

/**
 * Loads the built-in sensitive-field-name / redaction-wrapper patterns from
 * {@code logredact-default-patterns.yaml} on the classpath and, optionally,
 * an additional user-supplied YAML config whose lists are added on top of
 * (not a replacement for) the defaults.
 */
public final class SensitiveFieldMatcher {

    private final Set<String> sensitivePatterns = new LinkedHashSet<>();
    private final Set<String> redactionWrappers = new LinkedHashSet<>();
    private final Set<String> redactionSuffixes = new LinkedHashSet<>();

    private SensitiveFieldMatcher() {
    }

    public static SensitiveFieldMatcher loadDefault() {
        SensitiveFieldMatcher matcher = new SensitiveFieldMatcher();
        try (InputStream in = SensitiveFieldMatcher.class
                .getResourceAsStream("/logredact-default-patterns.yaml")) {
            if (in == null) {
                throw new IllegalStateException("Bundled logredact-default-patterns.yaml missing from classpath");
            }
            matcher.mergeFrom(in);
        } catch (IOException e) {
            throw new IllegalStateException("Failed to load default pattern config", e);
        }
        return matcher;
    }

    public SensitiveFieldMatcher withUserConfig(Path configPath) {
        try (InputStream in = Files.newInputStream(configPath)) {
            mergeFrom(in);
        } catch (IOException e) {
            throw new IllegalArgumentException("Failed to read --config file: " + configPath, e);
        }
        return this;
    }

    @SuppressWarnings("unchecked")
    private void mergeFrom(InputStream in) {
        Yaml yaml = new Yaml(new SafeConstructor(new LoaderOptions()));
        Object loaded = yaml.load(in);
        if (!(loaded instanceof Map)) {
            return;
        }
        Map<String, Object> root = (Map<String, Object>) loaded;
        addAllNormalized(sensitivePatterns, (List<String>) root.getOrDefault("sensitivePatterns", List.of()));
        addAllNormalized(redactionWrappers, (List<String>) root.getOrDefault("redactionWrappers", List.of()));
        addAllNormalized(redactionSuffixes, (List<String>) root.getOrDefault("redactionSuffixes", List.of()));
    }

    private void addAllNormalized(Set<String> target, List<String> values) {
        for (String v : values) {
            target.add(normalize(v));
        }
    }

    /** Lowercases and strips underscores/hyphens so apiKey / api_key / API-KEY all normalize the same. */
    static String normalize(String name) {
        return name.toLowerCase(Locale.ROOT).replaceAll("[_\\-]", "");
    }

    /** Returns the first sensitive pattern this identifier name matches, or null if none. */
    public String matchSensitive(String identifierName) {
        String normalized = normalize(identifierName);
        for (String pattern : sensitivePatterns) {
            if (normalized.contains(pattern)) {
                return pattern;
            }
        }
        return null;
    }

    /** True if a method call with this name looks like a redaction/masking wrapper. */
    public boolean isRedactionWrapperCall(String methodName) {
        String normalized = normalize(methodName);
        for (String wrapper : redactionWrappers) {
            if (normalized.contains(wrapper)) {
                return true;
            }
        }
        for (String suffix : redactionSuffixes) {
            if (normalized.endsWith(suffix)) {
                return true;
            }
        }
        return false;
    }

    public List<String> sensitivePatternsView() {
        return new ArrayList<>(sensitivePatterns);
    }
}
