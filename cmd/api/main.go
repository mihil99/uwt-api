package main

import (
	server "github.com/mihil99/uwt-api/internal/server"
)

func main() {
	server := server.Create()
	server.Run()
}
