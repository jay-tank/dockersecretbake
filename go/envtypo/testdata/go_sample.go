package sample

import "os"

func loadConfig() {
	secret := os.Getenv("JWT_SECRET")
	_ = secret
	apiKey, _ := os.LookupEnv("API_KEY")
	_ = apiKey
}
