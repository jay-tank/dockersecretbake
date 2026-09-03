package auth

import "os"

func sign() string {
	secret := os.Getenv("JWT_SECRET")
	return secret
}

func verify() string {
	secret := os.Getenv("JWT_SECRET")
	return secret
}

func refresh() string {
	secret := os.Getenv("JWT_SECRET")
	return secret
}
