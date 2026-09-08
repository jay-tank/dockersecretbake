package main

import "os"

func loadSecret() string {
	return os.Getenv("ENCRYPTION_KEY")
}
