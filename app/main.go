package main

import (
	"app/api"
	"app/log"
)

func main() {
	// `log.ConfigureLog()` is a function call that is configuring the logging settings for the
	// application. It is likely setting up log levels, log output destination, log formatting, or other
	// logging-related configurations.
	log.ConfigureLog()
	// `api.SetupServer()` is likely a function call that sets up and starts the server for the
	// application. This function is responsible for initializing the server, setting up routes, handling
	// requests, and starting the server to listen for incoming connections.
	api.SetupServer()
}
