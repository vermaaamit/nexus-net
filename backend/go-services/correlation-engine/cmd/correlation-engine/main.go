package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/nexus-net/correlation-engine/internal/interfaces/http/handlers"
)

func main() {
	handler := handlers.NewCorrelationHandler()

	http.HandleFunc("/api/v1/health", handler.HealthCheck)
	http.HandleFunc("/api/v1/correlation/incidents", handler.GetIncidents)

	port := ":8084"
	fmt.Printf("NEXUS-NET Engine E04 (Cross-Layer Correlation Engine) running on %s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
