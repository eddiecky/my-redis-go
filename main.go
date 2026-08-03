package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"my-redis-go/handler"
	"my-redis-go/store"
)

const defaultPort = "6379"

func main() {
	port := defaultPort
	var password string
	if len(os.Args) > 1 {
		port = os.Args[1]
	}
	if len(os.Args) > 2 {
		password = os.Args[2]
	}

	// Initialize the in-memory store
	dataStore := store.New()

	// Create command handler
	cmdHandler := handler.New(dataStore, password)

	// Start listening
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to listen on port %s: %v", port, err)
	}
	defer listener.Close()

	fmt.Printf("🚀 my-redis-go listening on port %s\n", port)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\nShutting down server...")
		listener.Close()
		os.Exit(0)
	}()

	// Accept connections
	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}

		go cmdHandler.HandleConnection(conn)
	}
}
