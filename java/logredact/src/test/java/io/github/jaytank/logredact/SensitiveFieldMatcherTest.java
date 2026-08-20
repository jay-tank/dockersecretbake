package io.github.jaytank.logredact;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;

import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertTrue;

class SensitiveFieldMatcherTest {

    @Test
    void matchesBuiltInPatternsCaseInsensitivelyAndWithSeparators() {
        SensitiveFieldMatcher matcher = SensitiveFieldMatcher.loadDefault();

        assertNotNull(matcher.matchSensitive("password"));
        assertNotNull(matcher.matchSensitive("Password"));
        assertNotNull(matcher.matchSensitive("userPassword"));
        assertNotNull(matcher.matchSensitive("api_key"));
        assertNotNull(matcher.matchSensitive("apiKey"));
        assertNotNull(matcher.matchSensitive("API-KEY"));
        assertNotNull(matcher.matchSensitive("cardNumber"));
        assertNotNull(matcher.matchSensitive("ssn"));
        assertNotNull(matcher.matchSensitive("dateOfBirth"));
    }

    @Test
    void doesNotMatchUnrelatedNames() {
        SensitiveFieldMatcher matcher = SensitiveFieldMatcher.loadDefault();

        assertNull(matcher.matchSensitive("username"));
        assertNull(matcher.matchSensitive("orderId"));
        assertNull(matcher.matchSensitive("itemCount"));
    }

    @Test
    void recognizesBuiltInRedactionWrappers() {
        SensitiveFieldMatcher matcher = SensitiveFieldMatcher.loadDefault();

        assertTrue(matcher.isRedactionWrapperCall("mask"));
        assertTrue(matcher.isRedactionWrapperCall("redact"));
        assertTrue(matcher.isRedactionWrapperCall("sanitizeInput"));
        assertTrue(matcher.isRedactionWrapperCall("toMasked"));
        assertTrue(matcher.isRedactionWrapperCall("getPasswordRedacted"));
        assertFalse(matcher.isRedactionWrapperCall("getPassword"));
    }

    @Test
    void userConfigExtendsBuiltInListsRatherThanReplacingThem(@TempDir Path tempDir) throws IOException {
        Path config = tempDir.resolve("extra.yaml");
        Files.writeString(config, """
                sensitivePatterns:
                  - shoesize
                redactionWrappers:
                  - scramble
                """);

        SensitiveFieldMatcher matcher = SensitiveFieldMatcher.loadDefault().withUserConfig(config);

        // new pattern from user config
        assertNotNull(matcher.matchSensitive("shoeSize"));
        // built-in patterns still present
        assertNotNull(matcher.matchSensitive("password"));
        // new wrapper from user config
        assertTrue(matcher.isRedactionWrapperCall("scrambleValue"));
        // built-in wrapper still present
        assertTrue(matcher.isRedactionWrapperCall("mask"));
    }
}
