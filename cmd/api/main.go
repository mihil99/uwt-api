// Package main is the entry point for the UWT API application.
package main

import (
	"log"

	server "github.com/mihil99/uwt-api/internal/server"
)

// main initializes and starts the HTTP server.
func main() {
	apiServer, dbPool, err := server.Create()
	if err != nil {
		log.Fatalf("failed to initialize server: %v", err)
	}
	defer dbPool.Close()
	if err := apiServer.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
