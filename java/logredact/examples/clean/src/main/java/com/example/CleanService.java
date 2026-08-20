package com.example;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

public class CleanService {

    private static final Logger log = LoggerFactory.getLogger(CleanService.class);

    public void login(String username, String password) {
        // safe: does not log the password at all
        log.info("login attempt for {}", username);
    }

    public void chargeCard(User user) {
        // safe: explicitly masked before logging
        log.debug("charging card {}", mask(user.getCardNumber()));
    }

    public void auditToken(String apiKey) {
        // safe: redact() wrapper is a recognized escape hatch
        System.out.println("using apiKey=" + redact(apiKey));
    }

    public void printSummary(Order order) {
        // safe: Order has no sensitive-looking fields
        log.info("order summary: {}", order);
    }

    private static String mask(String value) {
        return value == null ? null : "***" + value.substring(Math.max(0, value.length() - 4));
    }

    private static String redact(String value) {
        return "[REDACTED]";
    }

    public static class User {
        private String username;
        private String cardNumber;

        public String getCardNumber() {
            return cardNumber;
        }
    }

    public static class Order {
        private String orderId;
        private int itemCount;
    }
}
