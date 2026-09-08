package testdata

import "net/http"

func GetUser(w http.ResponseWriter, r *http.Request) { // spanvet:ignore
	w.Write([]byte("ok"))
}
