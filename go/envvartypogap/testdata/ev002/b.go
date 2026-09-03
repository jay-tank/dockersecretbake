package svc

import "os"

// API_KEYS (plural) is a distinct, deliberately-pluralized variable that
// happens to be used consistently in multiple places, same as API_KEY.
// envvartypogap can't know intent from text alone, so it flags this as a
// lower-confidence EV002 warning rather than an EV001 blocker.
func loadKeySet() string {
	return os.Getenv("API_KEYS")
}

func reloadKeySet() string {
	return os.Getenv("API_KEYS")
}
