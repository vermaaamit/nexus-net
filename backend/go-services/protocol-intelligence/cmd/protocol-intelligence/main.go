package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/nexus-net/protocol-intelligence/internal/interfaces/http/handlers"
)

func main() {
	handler := handlers.NewProtocolHandler()

	http.HandleFunc("/api/v1/health", handler.HealthCheck)
	http.HandleFunc("/api/v1/protocol/analyze", handler.AnalyzeFlow)

	port := ":8082"
	fmt.Printf("NEXUS-NET Engine E02 (Protocol Intelligence) running on %s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
