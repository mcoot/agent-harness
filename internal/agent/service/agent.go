package service

import (
	"context"
	"fmt"

	"github.com/zendev-sh/goai"
	"github.com/zendev-sh/goai/provider/anthropic"
)

type Agent struct {
}

func NewAgent() *Agent {
	return &Agent{}
}

func (a *Agent) Run(ctx context.Context) error {
	model := anthropic.Chat("claude-haiku-4-5-20251001")

	result, err := goai.GenerateText(
		ctx,
		model,
		goai.WithPrompt("What's your favourite colour?"),
	)
	if err != nil {
		return err
	}

	fmt.Println(result.Text)
	fmt.Printf("Tokens: %d / %d\n", result.TotalUsage.InputTokens, result.TotalUsage.OutputTokens)
	return nil
}
