package svc

import "os"

func connectPrimary() string {
	return os.Getenv("API_KEY")
}

func connectRetry() string {
	return os.Getenv("API_KEY")
}
