// Package examples shows a realistic net/http handler with no OpenTelemetry
// span creation anywhere in its body. Run otelspangap against this file to
// see it flagged:
//
//	otelspangap check examples/uninstrumented_handler.go
package examples

import (
	"encoding/json"
	"net/http"
)

// GetOrder looks up an order and writes it back as JSON. It calls a
// downstream repository, hits the database, and returns — with no span
// created anywhere along the way, so this request is invisible in traces.
func GetOrder(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	order, err := lookupOrder(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func lookupOrder(id string) (map[string]string, error) {
	return map[string]string{"id": id, "status": "shipped"}, nil
}
