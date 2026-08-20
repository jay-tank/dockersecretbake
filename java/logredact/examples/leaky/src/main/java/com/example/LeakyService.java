package com.example;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

public class LeakyService {

    private static final Logger log = LoggerFactory.getLogger(LeakyService.class);

    public void login(String username, String password) {
        // LR001: bare identifier named "password"
        log.info("login attempt for {} with password {}", username, password);
    }

    public void chargeCard(User user) {
        // LR001: getter on a sensitive field
        log.debug("charging card {}", user.getCardNumber());
        // LR001: field access on a sensitive field
        log.warn("cvv on file: " + user.cvv);
    }

    public void printReceipt(User user) {
        // LR002: whole object with sensitive fields passed to a log call
        log.info("processed user: {}", user);
    }

    public void auditToken(String apiKey) {
        // LR001: string concatenation still counts
        System.out.println("using apiKey=" + apiKey);
    }

    public void safeLogging(User user) {
        // Not flagged: wrapped in a recognized redaction helper
        log.info("card on file: {}", mask(user.getCardNumber()));
        log.info("password hash ok for {}", user.getUsername());
    }

    private static String mask(String value) {
        return "***";
    }

    public static class User {
        private String username;
        private String cardNumber;
        String cvv;

        public String getUsername() {
            return username;
        }

        public String getCardNumber() {
            return cardNumber;
        }
    }
}
