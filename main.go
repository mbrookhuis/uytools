package main

import (
	"log"
	"uytools/cmd"
	"uytools/pkg/config"
	"uytools/pkg/logger"
)

func main() {
	// 1. Load Configuration
	err := config.LoadConfig("configsm.yaml")
	if err != nil {
		log.Fatalf("Could not load configuration: %v", err)
	}

	// 2. Initialize Logger using the loaded config
	logger.SetupFromConfig()

	// 3. Execute CLI
	cmd.Execute()
}
