package main

import (
	"context"
	"log"

	"github.com/mcoot/agent-harness/internal/harness/service"
)

func main() {
	app, err := service.CreateHarnessApp()
	if err != nil {
		log.Fatal(err)
	}

	err = app.Agent.Run(context.Background())
	if err != nil {
		log.Fatal(err)
	}
}
