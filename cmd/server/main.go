package main

import (
	"GoC2C-Framework/internal/router"
	"fmt"
	"github.com/go-chi/chi/v5"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

// The interface and port the listener will bind to
const serverAddr = "127.0.0.1" // 127.0.0.1 for testing locally
const serverPort = "8080"

func main() {

	sigChan := make(chan os.Signal, 1)                      // sigChan allows for Go routines to communicate with one another - Cisco Field Notice FN64032 – Upgrade Recommended for Nexus 3000 Series SwitchesSigChan will block the program at the point that it is reference
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM) // Tells the OS that "Ctrl C" should instead of killing the program, turn off SigChan and let the program continue (After go subroutine)

	r := chi.NewRouter() // Creates new router from the Chi library

	router.SetupRoutes(r) // Calls the SetupRoutes function in routes.go to handle routing the connections to the correct handler

	serverAddrPort := fmt.Sprintf("%s:%s", serverAddr, serverPort) // Combines the server address and port into one string 127.0.0.1:8080 for example - Saves it as the serverAddrPort variable

	log.Printf("Server listening on %s\n", serverAddrPort) // Prints a log message stating that the server has started listening
	// You have to state this before the server actually starts because once it does, the program will sit at ListenAndServe forever and not continue processing any code after it

	go func() { // Anonymous function - It has no name and is simply immediately called and run
		// go func - Creates a new go routine, this code will now be run in a separate routine to the rest of the program, freeing up the main go routine to continue running code
		err := http.ListenAndServe(serverAddrPort, r) // ListenAndServe binds to serverAddrPort and starts waiting for HTTP requests, passing incoming requests to "r" (the router)
		if err != nil {
			log.Fatal(err) // If there is an error, log it and crash the program
		}
	}()

	<-sigChan // Blocks the program until it's released to allow it to gracefully exit after executing everything below this
	fmt.Println("Shutting down server...")

}
