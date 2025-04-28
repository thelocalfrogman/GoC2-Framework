package router

import (
	"log"
	"net/http"
)

func RootHandler(w http.ResponseWriter, r *http.Request) {
	// w http.ResponseWriter = The steam that you can write data to, that will be a response back to the client
	// r *http.Request = The incoming HTTP request data

	log.Printf("You hit the endpoint: %s\n", r.URL.Path) // This logs the path that the user hit

	w.Write([]byte("Hello World!")) // This responds to the browser or whatever made the request with "Hello World!"
}

func GoodbyeHandler(w http.ResponseWriter, r *http.Request) {
	// w http.ResponseWriter = The steam that you can write data to, that will be a response back to the client
	// r *http.Request = The incoming HTTP request data

	log.Printf("You hit the endpoint: %s\n", r.URL.Path) // This logs the path that the user hit

	w.Write([]byte("Goodbye World!")) // This responds to the browser or whatever made the request with "Goodbye World!"
}
