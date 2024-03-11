package main

import (
	"encoding/json"

	"github.com/tmc/langchaingo/llms"
)

func (t *Tools) finalResponse(text string) {
	t.conf.Logger.Infof("Final response: %v", text)
}

func init() {
	functions = append(functions,
		FunctionDefinition{
			Name:        "finalResponse",
			Description: "Provide the final response to the user query",
			Parameters: json.RawMessage(`{
			"type": "object", 
			"properties": {
				"response": {"type": "string", "description": "The final response to the user query"}
			}, 
			"required": ["response"]
		}`),
			Call: func(t *Tools, c *Call) (llms.MessageContent, bool) {
				text, ok := c.Input["response"].(string)
				if !ok {
					t.log.Errorf("function call: %#v", c)
					t.log.Fatal("invalid input")
				}

				t.log.Infof("Call tool: %s(%q)", c.Tool, text)
				t.finalResponse(text)

				return llms.MessageContent{}, false
			},
		},
	)
}
