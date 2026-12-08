// Package main is the entry point for the UWT API application.
package main

import (
	"context"
	"log"

	server "github.com/mihil99/uwt-api/internal/server"
)

// main initializes and starts the HTTP server.
func main() {
	apiServer, dbPool, telemetryShutdown, err := server.Create()
	if err != nil {
		log.Fatalf("failed to initialize server: %v", err)
	}
	defer dbPool.Close()
	defer func() {
		if err := telemetryShutdown(context.Background()); err != nil {
			log.Printf("failed to shutdown telemetry: %v", err)
		}
	}()
	if err := apiServer.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
