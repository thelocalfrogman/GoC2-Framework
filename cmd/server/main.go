package main

import (
	"GoC2C-Framework/internal/router"
	"fmt"
	"github.com/go-chi/chi/v5"
	"log"
	"net/http"
)

// The interface and port the listener will bind to
const serverAddr = "127.0.0.1" // 127.0.0.1 for testing locally
const serverPort = "8080"

func main() {
	r := chi.NewRouter() // Creates new router from the Chi library

	router.SetupRoutes(r) // Calls the SetupRoutes function in routes.go to handle routing the connections to the correct handler

	serverAddrPort := fmt.Sprintf("%s:%s", serverAddr, serverPort) // Combines the server address and port into one string 127.0.0.1:8080 for example - Saves it as the serverAddrPort variable

	log.Printf("Server listening on %s\n", serverAddrPort) // Prints a log message stating that the server has started listening
	// You have to state this before the server actually starts because once it does, the program will sit at ListenAndServe forever and not continue processing any code after it

	err := http.ListenAndServe(serverAddrPort, r) // ListenAndServe binds to serverAddrPort and starts waiting for HTTP requests, passing incoming requests to "r" (the router)
	if err != nil {
		log.Fatal(err) // If there is an error, log it and crash the program
	}

}
