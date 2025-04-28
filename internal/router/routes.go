package router

import "github.com/go-chi/chi/v5"

func SetupRoutes(r chi.Router) {
	r.Get("/", RootHandler) // When a get request is sent to the root URL of the server ("/") - then the program calls the RootHandler function in handlers.go
	r.Get("/Goodbye", GoodbyeHandler)
}
