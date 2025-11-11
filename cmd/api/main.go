// Package main is the entry point for the UWT API application.
package main

import (
	server "github.com/mihil99/uwt-api/internal/server"
)

// main initializes and starts the HTTP server.
func main() {
	apiServer, dbPool := server.Create()
	defer dbPool.Close()
	apiServer.Run()
}
