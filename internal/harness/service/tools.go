package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/zendev-sh/goai"
)

type ToolsProvider struct {
}

func NewToolsProvider() *ToolsProvider {
	return &ToolsProvider{}
}

func (t *ToolsProvider) GetTools() []goai.Tool {
	return []goai.Tool{
		{
			Name:        "calculate",
			Description: "Perform basic arithmetic",
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"operator": {
						"type": "string", 
						"enum": ["plus", "minus", "multiply", "divide"], 
						"description": "Operator to apply"
					},
					"firstOperand": {
						"type": "integer",
						"description": "First operand to apply the operation to"
					},
					"firstOperand": {
						"type": "integer",
						"description": "Second operand to apply the operation to"
					}
				},
				"required": ["operator", "firstOperand", "secondOperand"]
			}`),
			Execute: func(_ context.Context, input json.RawMessage) (string, error) {
				var args struct {
					Operator      string `json:"operator"`
					FirstOperand  int    `json:"firstOperand"`
					SecondOperand int    `json:"secondOperand"`
				}
				if err := json.Unmarshal(input, &args); err != nil {
					return "", err
				}
				var result int
				switch args.Operator {
				case "plus":
					result = args.FirstOperand + args.SecondOperand
				case "minus":
					result = args.FirstOperand - args.SecondOperand
				case "multiply":
					result = args.FirstOperand * args.SecondOperand
				case "divide":
					if args.SecondOperand == 0 {
						return "", errors.New("cannot divide by 0")
					}
					result = args.FirstOperand / args.SecondOperand
				}

				return fmt.Sprintf("{\"result\": %d}", result), nil
			},
		},
	}
}
