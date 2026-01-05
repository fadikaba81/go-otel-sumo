package main

import (
	"encoding/json"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
)

type Order struct {
	ID        string  `json:"id"`
	Amount    float64 `json:"amount"`
	CreatedAt string  `json:"created_at"`
}

var tracer = otel.Tracer("order-api")

func createOrder(w http.ResponseWriter, r *http.Request) {

	_, span := tracer.Start(r.Context(), "CreateOrder")
	defer span.End()

	time.Sleep(100 * time.Millisecond)

	order := Order{
		ID:        "ORD-0001",
		Amount:    36.50,
		CreatedAt: time.Now().Format(time.RFC3339),
	}

	span.AddEvent("OrderCreated")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}
