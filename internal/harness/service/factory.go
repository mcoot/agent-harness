package service

import (
	"github.com/mcoot/agent-harness/internal/harness/models"
	"github.com/zendev-sh/goai/provider/anthropic"
)

type HarnessApp struct {
	Agent *Agent
}

func CreateHarnessApp() (*HarnessApp, error) {
	toolsProvider := NewToolsProvider()

	model := anthropic.Chat(string(models.ModelIDClaudeHaiku45))

	agent := NewAgent(model, toolsProvider.GetTools())

	return &HarnessApp{
		Agent: agent,
	}, nil
}
