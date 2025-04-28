package router

import (
	"GoC2C-Framework/internal/middleware"
	"log"
	"net/http"
)

func RootHandler(w http.ResponseWriter, r *http.Request) {
	// w http.ResponseWriter = The steam that you can write data to, that will be a response back to the client
	// r *http.Request = The incoming HTTP request data
	agentUUID, _ := r.Context().Value(middleware.AgentUUIDKey).(string)

	log.Printf("Endpoint %s has been hit by agent %s: \n", r.URL.Path, agentUUID) // This logs the path that the agent hit and it's UUID

	w.Write([]byte("Hello World!")) // This responds to the agent with "Hello World!"
}
