package agent

import (
	"GoC2C-Framework/internal/config"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"time"
)

type Agent struct { // Creates a struct for our agent
	Config *config.Config // Calls upon the config struct in config.go - Struct within a struct

	client *http.Client // Creates the client - Pointer to http.Client

	stopChan chan struct{} // Channel that will be used to stop the agent

	// Initialising variables that will state if the agent is running & connected - That will influence the flow of logic
	running   bool
	connected bool
}

// NewAgent Creates a constructor
func NewAgent(config *config.Config) *Agent {
	return &Agent{
		Config:    config,
		client:    &http.Client{Timeout: config.RequestTimeout}, // Grabs the default value from the config in config.go
		stopChan:  make(chan struct{}),                          // Creates an empty channel
		running:   false,                                        // By default, the agent will not be running or connected
		connected: false,
	}
}

// Start - Creating a method you can call on the instance of the struct
func (a *Agent) Start() error { // "error" is there so that this function can return errors if needed
	if a.running {              // Check if the agent is already running
		return fmt.Errorf("Already Running.")
	}
	a.running = true // Set it to run

	go a.runLoop() // Starts run loop in a new go routine

	return nil // Returns success
}

func (a *Agent) Stop() error {
	if !a.running {
		return fmt.Errorf("Agent not running.")
	}

	close(a.stopChan) // Activate StopChan
	a.running = false // Set running to false since it has stopped

	fmt.Println("Stopping agent.")
	return nil
}

// runLoop is an infinite for loop that is going to send requests, receive and process responses, sleep and keep going until signalled to stop
func (a *Agent) runLoop() {
	for { // Infinite for loop for it to run indefinitely
		select {
		case <-a.stopChan: // If StopChan is activated...
			return // Break out of for loop
		default:
			sleepTime := a.CalculateSleepWithJitter()
			// Connect
			err := a.Connect() // Calls "Connect" function
			if err != nil {    // Error check
				fmt.Printf("Error connecting to agent: %s\n", err)
				time.Sleep(sleepTime) // Add a delay between attempting to reconnect again
				continue              // Don't let the program stop if it errors out, have it continue to try to connect
			}

			// Send Request
			resp, err := a.SendRequest(a.Config.Endpoint) // "resp" gets the response back from the client - We then send our request with SendRequest
			if err != nil {
				fmt.Printf("Error sending request: %s\n", err)
				time.Sleep(sleepTime)
				continue
			}

			// Process response
			body, err := io.ReadAll(resp.Body) // Turns response into stream that Go can work with
			resp.Body.Close()

			if err != nil {
				fmt.Printf("Error reading response body: %s\n", err)

			} else {
				log.Printf("Response: %s\n", string(body))
			}

			// Sleep
			time.Sleep(sleepTime) // Sleep until it repeats the process over again
		}
	}
}

func (a *Agent) Connect() error { // Receiver function
	url := fmt.Sprintf("http://%s/", a.GetTargetAddress())

	req, err := http.NewRequest("GET", url, nil) // Configure request for connection
	if err != nil {
		return fmt.Errorf("Error creating request: %s", err)
	}

	resp, err := a.client.Do(req) // Send the request for connection
	if err != nil {
		return fmt.Errorf("Error sending request: %s", err)
	}
	defer resp.Body.Close()

	a.connected = true
	return nil
}

// GetTargetAddress gets the target host and port for the Connect function
func (a *Agent) GetTargetAddress() string {
	return fmt.Sprintf("%s:%s", a.Config.TargetHost, a.Config.TargetPort)
}

func (a *Agent) SendRequest(endpoint string) (*http.Response, error) {
	if !a.connected {
		return nil, fmt.Errorf("Agent not connected")
	}

	url := fmt.Sprintf("http://%s%s", a.GetTargetAddress(), endpoint)

	req, err := http.NewRequest("GET", url, nil) // Create new request
	if err != nil {
		return nil, fmt.Errorf("Error creating request: %v\n", err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0")      // Manipulates the User-Agent value, part of the request to Mozilla/5.0 as a way of identifying the agent to the server in the future
	req.Header.Set("X-Agent-ID", a.Config.AgentUUID) // Will send this agents UUID along with every request for the server to recognise it - You would change this to something less obvious if actually deploying

	resp, err := a.client.Do(req) // Send request
	if err != nil {
		a.connected = false
		return nil, fmt.Errorf("Error connecting to agent: %v\n", err)
	}
	return resp, nil

}

func (a *Agent) CalculateSleepWithJitter() time.Duration {
	jitterFactor := 1.0 + (rand.Float64() * a.Config.Jitter / 100)
	return time.Duration(float64(a.Config.Sleep) * jitterFactor)
}
