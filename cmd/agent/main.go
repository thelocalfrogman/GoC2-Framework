package main

import (
	"GoC2C-Framework/internal/agent"
	"GoC2C-Framework/internal/config"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

// Entry point for the agent to connect to

func main() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM) // Allows us to stop the program at a certain point and release it with Ctrl C

	agentConfig := config.NewConfig() // Initialising the struct instance from config.go with all the default parameters into here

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
