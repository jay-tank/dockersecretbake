//go:build ignore

// This file is a standalone fixture for otelspangap itself, not a buildable
// part of this Go module — it references the real OpenTelemetry SDK, which
// this module deliberately does not depend on. See examples/README.md.
package examples

import (
	"encoding/json"
	"net/http"

	"go.opentelemetry.io/otel"
)

var tracer = otel.Tracer("examples")

// GetOrderInstrumented is the same handler as GetOrder, with a span wrapped
// around the request — otelspangap will not flag this one.
func GetOrderInstrumented(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "GetOrder")
	defer span.End()

	id := r.URL.Query().Get("id")

	order, err := lookupOrder(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	_ = ctx
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}
