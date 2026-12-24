package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/nexus-net/telecom-intelligence/internal/interfaces/http/handlers"
)

func main() {
	handler := handlers.NewTelecomHandler()

	http.HandleFunc("/api/v1/health", handler.HealthCheck)
	http.HandleFunc("/api/v1/telecom/kpis", handler.GetKPIs)

	port := ":8083"
	fmt.Printf("NEXUS-NET Engine E03 (Telecom Network Intelligence) running on %s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
