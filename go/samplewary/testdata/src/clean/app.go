package app

import "log"

// No sampling configuration at all - nothing for samplewary to flag.
func handler() {
	log.Println("request handled")
}
