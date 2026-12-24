package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/nexus-net/optimization-engine/internal/interfaces/http/handlers"
)

func main() {
	handler := handlers.NewOptimizationHandler()

	http.HandleFunc("/api/v1/health", handler.HealthCheck)
	http.HandleFunc("/api/v1/optimization/actions", handler.GetActions)
	http.HandleFunc("/api/v1/optimization/approve", handler.ApproveAction)

	port := ":8085"
	fmt.Printf("NEXUS-NET Engine E09 (Autonomous Optimization) running on %s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
