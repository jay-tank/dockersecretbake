package io.github.jaytank.logredact;

import com.github.javaparser.StaticJavaParser;
import com.github.javaparser.ast.CompilationUnit;
import org.junit.jupiter.api.Test;

import java.util.List;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

class LogRedactAnalyzerTest {

    private List<Finding> analyze(String source) {
        CompilationUnit cu = StaticJavaParser.parse(source);
        ClassFieldRegistry registry = new ClassFieldRegistry();
        registry.index(cu);
        LogRedactAnalyzer analyzer = new LogRedactAnalyzer(SensitiveFieldMatcher.loadDefault(), registry);
        return analyzer.analyze(cu, "Test.java");
    }

    @Test
    void flagsBareSensitiveIdentifierAsLr001() {
        List<Finding> findings = analyze("""
                class C {
                    private final org.slf4j.Logger log = null;
                    void m(String password) {
                        log.info("pw {}", password);
                    }
                }
                """);

        assertEquals(1, findings.size());
        assertEquals("LR001", findings.get(0).ruleId());
        assertEquals(Finding.Severity.BLOCKER, findings.get(0).severity());
    }

    @Test
    void flagsSensitiveGetterAsLr001() {
        List<Finding> findings = analyze("""
                class C {
                    org.slf4j.Logger log;
                    void m(User user) {
                        log.debug("card {}", user.getCardNumber());
                    }
                    static class User {
                        String getCardNumber() { return null; }
                    }
                }
                """);

        assertEquals(1, findings.size());
        assertEquals("LR001", findings.get(0).ruleId());
    }

    @Test
    void flagsSensitiveFieldAccessAsLr001() {
        List<Finding> findings = analyze("""
                class C {
                    org.slf4j.Logger log;
                    void m(User user) {
                        log.warn("cvv=" + user.cvv);
                    }
                    static class User {
                        String cvv;
                    }
                }
                """);

        assertEquals(1, findings.size());
        assertEquals("LR001", findings.get(0).ruleId());
    }

    @Test
    void flagsWholeObjectWithSensitiveFieldsAsLr002() {
        List<Finding> findings = analyze("""
                class C {
                    org.slf4j.Logger log;
                    void m(User user) {
                        log.info("user: {}", user);
                    }
                    static class User {
                        String password;
                        String username;
                    }
                }
                """);

        assertEquals(1, findings.size());
        assertEquals("LR002", findings.get(0).ruleId());
        assertEquals(Finding.Severity.WARNING, findings.get(0).severity());
    }

    @Test
    void doesNotFlagWhenWrappedInRedactionHelper() {
        List<Finding> findings = analyze("""
                class C {
                    org.slf4j.Logger log;
                    void m(User user) {
                        log.info("card {}", mask(user.getCardNumber()));
                    }
                    static String mask(String s) { return "***"; }
                    static class User {
                        String getCardNumber() { return null; }
                    }
                }
                """);

        assertTrue(findings.isEmpty());
    }

    @Test
    void doesNotFlagNonSensitiveNamesOrObjects() {
        List<Finding> findings = analyze("""
                class C {
                    org.slf4j.Logger log;
                    void m(Order order, String username) {
                        log.info("order {} for {}", order, username);
                    }
                    static class Order {
                        String orderId;
                        int itemCount;
                    }
                }
                """);

        assertTrue(findings.isEmpty());
    }

    @Test
    void detectsSystemOutPrintlnConcatenation() {
        List<Finding> findings = analyze("""
                class C {
                    void m(String apiKey) {
                        System.out.println("key=" + apiKey);
                    }
                }
                """);

        assertEquals(1, findings.size());
        assertEquals("LR001", findings.get(0).ruleId());
    }

    @Test
    void ignoresNonLoggingMethodCallsWithSensitiveLookingArgs() {
        List<Finding> findings = analyze("""
                class C {
                    void store(String password) {}
                    void m(String password) {
                        store(password);
                    }
                }
                """);

        assertTrue(findings.isEmpty());
    }
}
