package config

import "time"

// The file to define all the properties an agent will need configured

type Config struct { // A struct is like a class in python - A template of variables
	TargetHost string
	TargetPort string

	RequestTimeout time.Duration

	Sleep  time.Duration // An intentional delay between acting on requests from the agent
	Jitter float64       // An extra random amount of time before successive requests from the agent to not look predictable (Usually a scale between say 0% and 50% of the durartion of Sleep)

	AgentUUID string
	Endpoint  string
}

func NewConfig() *Config { // This is a constructor, that when called later, will provide an instance of our config below
	return &Config{
		// Sets some default values for the struct to have - These can be changed when called upon later
		TargetHost: "127.0.0.1",
		TargetPort: "8080",

		RequestTimeout: 30 * time.Second,

		Sleep:  5 * time.Second,
		Jitter: 50.00,

		AgentUUID: "",
		Endpoint:  "/",
	}
}
