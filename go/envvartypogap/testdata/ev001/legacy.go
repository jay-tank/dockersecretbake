package auth

import "os"

// legacyFallback has a typo'd env var name (JWT_SECERT instead of
// JWT_SECRET) and is only read here, once, in the whole codebase.
func legacyFallback() string {
	secret := os.Getenv("JWT_SECERT")
	return secret
}
