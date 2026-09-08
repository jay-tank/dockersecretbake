package auth

import "os"

// sign, verify, and refresh all read the correctly-spelled JWT_SECRET —
// three occurrences, consistent across the codebase.
func sign() string {
	return os.Getenv("JWT_SECRET")
}

func verify() string {
	return os.Getenv("JWT_SECRET")
}

func refresh() string {
	return os.Getenv("JWT_SECRET")
}
