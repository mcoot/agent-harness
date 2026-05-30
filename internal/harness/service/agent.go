package service

import (
	"bufio"
	"context"
	"fmt"
	"os"

	"github.com/zendev-sh/goai"
	"github.com/zendev-sh/goai/provider"
)

type Agent struct {
	model provider.LanguageModel
}

func NewAgent(
	model provider.LanguageModel,
) *Agent {
	return &Agent{
		model: model,
	}
}

func (a *Agent) Run(ctx context.Context) error {
	var messages []provider.Message

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("user> ")

		userInput, ok := getUserInputLine(scanner)
		if !ok {
			break
		}

		messages = append(messages, goai.UserMessage(userInput))

		stream, err := goai.StreamText(
			ctx,
			a.model,
			goai.WithMessages(messages...),
			goai.WithMaxSteps(5),
		)
		if err != nil {
			return err
		}

		for chunk := range stream.Stream() {
			fmt.Print(chunk.Text)
		}
		fmt.Println()

		if err := stream.Err(); err != nil {
			return err
		}

		messages = append(messages, stream.Result().ResponseMessages...)
	}

	return nil
}

func getUserInputLine(scanner *bufio.Scanner) (string, bool) {
	if !scanner.Scan() {
		return "", false
	}
	return scanner.Text(), true
}
