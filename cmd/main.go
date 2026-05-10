package main

import (
	"fmt"
	"net/http"
	"ride-sync/internal/server"
)

func main() {
	server := &http.Server{
		Addr:    ":8080",
		Handler: server.Routes(),
	}
	fmt.Println("server starting on port 8080")
	if err := server.ListenAndServe(); err != nil {
		panic(fmt.Errorf("failed to start server: %w", err))
	}
}
