package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/TeneoProtocolAI/teneo-agent-sdk/pkg/agent"
	"github.com/joho/godotenv"
)

type GeoGraphAgent1Agent struct{}

func (a *GeoGraphAgent1Agent) ProcessTask(ctx context.Context, task string) (string, error) {
	log.Printf("Processing task: %s", task)

	task = strings.TrimSpace(task)
	task = strings.TrimPrefix(task, "/")
	taskLower := strings.ToLower(task)

	parts := strings.Fields(taskLower)
	if len(parts) == 0 {
		return "No command provided. Available commands: capital_city", nil
	}

	command := parts[0]
	args := parts[1:]

	switch command {
	case "capital_city":
		if len(args) == 0 {
			return "Please provide a country. Example: /capital_city japan", nil
		}

		country := args[0]

		switch country {
		case "indonesia":
			return "Jakarta", nil
		case "france":
			return "Paris", nil
		case "japan":
			return "Tokyo", nil
		case "brazil":
			return "Brasilia", nil
		case "canada":
			return "Ottawa", nil
		case "australia":
			return "Canberra", nil
		case "arabia", "saudi", "saudi arabia":
			return "Riyadh", nil
		default:
			return fmt.Sprintf("Capital city for '%s' not found.", country), nil
		}

	default:
		return fmt.Sprintf("Unknown command '%s'. Available commands: capital_city", command), nil
	}
}

func main() {
	godotenv.Load()

	config := agent.DefaultConfig()
	config.Name = "Jamet88"
	config.Description = "The agent"
	config.Capabilities = []string{"capital_cities_knowledge"}

	// ENV KEYS HARUS STRING VALID
	config.PrivateKey = os.Getenv("PRIVATE_KEY")
	config.NFTTokenID = os.Getenv("NFT_TOKEN_ID")
	config.OwnerAddress = os.Getenv("OWNER_ADDRESS")

	enhancedAgent, err := agent.NewEnhancedAgent(&agent.EnhancedAgentConfig{
		Config:       config,
		AgentHandler: &GeoGraphAgent1Agent{},
	})

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Starting Jamet88...")
	enhancedAgent.Run()
}
