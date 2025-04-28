package main

import (
	"GoC2C-Framework/internal/agent"
	"GoC2C-Framework/internal/config"
	"fmt"
	"github.com/google/uuid"
	"os"
	"os/signal"
	"syscall"
)

// Entry point for the agent to connect to

func main() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM) // Allows us to stop the program at a certain point and release it with Ctrl C

	agentConfig := config.NewConfig() // Initialising the struct instance from config.go with all the default parameters into here

	agentConfig.AgentUUID = uuid.New().String() // Generates new UUID
	// This is flawed because, as it is, every time this process restarts on the target machine, this will run again and a new UUID will be generated which defeats the purpose. While this is not important for development purposes - Implement the Go Build / Go Embed system that Faan talks about in recording to fix this issue

	fmt.Printf("Starting agent %s\n", agentConfig.AgentUUID)

	c2Agent := agent.NewAgent(agentConfig) // c2Agent will = The config from the config.go constructor

	err := c2Agent.Start() // Start the agent
	if err != nil {
		fmt.Printf("Error starting agent: %s\n", err)
		os.Exit(1)
	}
	fmt.Println("Agent started")
	fmt.Printf("Connected to: %s\n", c2Agent.GetTargetAddress())

	<-sigChan // Block the main go routine when it gets here - until Ctrl C
	fmt.Println("Agent stopped")
	c2Agent.Stop()

}
