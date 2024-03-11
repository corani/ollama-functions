package main

import (
	"encoding/json"

	"github.com/charmbracelet/log"
	"github.com/tmc/langchaingo/llms"
)

func NewResponseTool(t *Tools) *ResponseTool {
	return &ResponseTool{
		conf: t.conf,
		log:  t.conf.Logger,
	}
}

type ResponseTool struct {
	conf *Config
	log  *log.Logger
}

func (t *ResponseTool) dispatch(c *Call) (llms.MessageContent, bool) {
	text, ok := c.Input["response"].(string)
	if !ok {
		t.log.Errorf("function call: %#v", c)
		t.log.Fatal("invalid input")
	}

	t.log.Infof("Call tool: %s(%q)", c.Tool, text)
	t.finalResponse(text)

	return llms.MessageContent{}, false
}

func (t *ResponseTool) finalResponse(text string) {
	t.log.Infof("Final response: %v", text)
}

func init() {
	register(func(t *Tools) {
		t.push(FunctionDefinition{
			Name:        "finalResponse",
			Description: "Provide the final response to the user query",
			Parameters: json.RawMessage(`{
				"type": "object", 
				"properties": {
					"response": {"type": "string", "description": "The final response to the user query"}
				}, 
				"required": ["response"]
			}`),
			Call: NewResponseTool(t).dispatch,
		})
	})
}
