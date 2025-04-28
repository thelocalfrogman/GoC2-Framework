package websocket

var WebSocketPort = 8080

type WebSocketServer struct {
	port int
}

// NewWebSocketServer is used to initialise the struct
func NewWebSocketServer(port int) *WebSocketServer {
	return &WebSocketServer{
		port: port,
	}
}

var GlobalWSServer *WebSocketServer // Sets global variable

func StartWebSocketServer() {
	GlobalWSServer = NewWebSocketServer(WebSocketPort)

	go func() { // Create go routine

	}
}
