package testdata

import "net/http"

func GetUser(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "GetUser")
	defer span.End()
	_ = ctx
	w.Write([]byte("ok"))
}
