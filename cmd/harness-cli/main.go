package main

import (
	"context"
	"log"

	"github.com/mcoot/agent-harness/internal/agent/service"
)

func main() {
	agent := service.NewAgent()

	err := agent.Run(context.Background())
	if err != nil {
		log.Fatal(err)
	}
}
