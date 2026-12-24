package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/nexus-net/vendor-gateway/internal/interfaces/http/handlers"
)

func main() {
	handler := handlers.NewGatewayHandler()

	http.HandleFunc("/api/v1/health", handler.HealthCheck)
	http.HandleFunc("/api/v1/vendors/normalize", handler.NormalizeMetric)
	http.HandleFunc("/api/v1/camara/qod/sessions", handler.ProvisionCAMARA)

	port := ":8086"
	fmt.Printf("NEXUS-NET Vendor & CAMARA Gateway running on %s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
