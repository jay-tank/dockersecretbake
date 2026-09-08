package testdata

import "net/http"

func GetUser(w http.ResponseWriter, r *http.Request) { // otelspangap:ignore
	w.Write([]byte("ok"))
}
