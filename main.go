package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/charmbracelet/log"
	"github.com/joho/godotenv"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/ollama"
	"github.com/tmc/langchaingo/schema"
)

var logger *log.Logger

func main() {
	logger = log.NewWithOptions(os.Stderr, log.Options{
		ReportTimestamp: true,
		TimeFormat:      time.TimeOnly,
		Level:           log.DebugLevel,
	})

	if err := godotenv.Load(); err != nil {
		logger.Fatal("Error loading .env file")
	}

	// TODO(daniel): add some flags for location and model. Maybe for the whole query?
	location := "Beijing"

	if len(os.Args) > 1 {
		location = os.Args[1]
	}

	model := "mistral:instruct"
	userQuery := fmt.Sprintf("What is the weather like in %s?", location)

	llm, err := ollama.New(
		ollama.WithModel(model),
		ollama.WithFormat("json"),
	)
	if err != nil {
		log.Fatal(err)
	}

	var msgs []llms.MessageContent

	msgs = append(msgs, llms.TextParts(schema.ChatMessageTypeSystem,
		systemMessage()))
	msgs = append(msgs, llms.TextParts(schema.ChatMessageTypeHuman,
		"Prefer metric units over imperial ones."))
	msgs = append(msgs, llms.TextParts(schema.ChatMessageTypeHuman,
		userQuery))

	ctx := context.Background()

	logger.Infof("Model: %v", model)
	logger.Infof("Query: %v", userQuery)

	for errors := 0; errors < 10; {
		resp, err := llm.GenerateContent(ctx, msgs)
		if err != nil {
			logger.Fatal(err)
		}

		choice1 := resp.Choices[0]
		msgs = append(msgs, llms.TextParts(schema.ChatMessageTypeAI, choice1.Content))

		if c := unmarshalCall(choice1.Content); c != nil {
			msg, ok := dispatchCall(c)
			if !ok {
				break
			}

			msgs = append(msgs, msg)
		} else {
			logger.Infof("Not a call: %v", choice1.Content)

			msgs = append(msgs, llms.TextParts(schema.ChatMessageTypeHuman,
				"Sorry, I don't understand. Please try again."))
			errors++
		}
	}
}

func systemMessage() string {
	bs, err := json.Marshal(functions)
	if err != nil {
		logger.Fatal(err)
	}

	return fmt.Sprintf(`You have access to the following tools:

%s

To use a tool, respond with a JSON object with the following structure: 
{
	"tool": <name of the called tool>,
	"tool_input": <parameters for the tool matching the above JSON schema>
}
`, string(bs))
}

type Call struct {
	Tool  string         `json:"tool"`
	Input map[string]any `json:"tool_input"`
}

func unmarshalCall(input string) *Call {
	var c Call

	if err := json.Unmarshal([]byte(input), &c); err == nil && c.Tool != "" {
		return &c
	}

	return nil
}

func validCall(name string) bool {
	for _, v := range functions {
		if v.Name == name {
			return true
		}
	}

	return false
}

func dispatchCall(c *Call) (llms.MessageContent, bool) {
	if !validCall(c.Tool) {
		logger.Errorf("invalid function call: %#v", c)

		return llms.TextParts(schema.ChatMessageTypeHuman, "Tool does not exist. Please try again."), true
	}

	// TODO(daniel): would be nice to have some automated mapping to the
	// actual function.
	switch c.Tool {
	case "getCurrentWeather":
		loc, ok := c.Input["location"].(string)
		if !ok {
			logger.Errorf("function call: %#v", c)
			logger.Fatal("invalid input")
		}
		unit, ok := c.Input["unit"].(string)
		if !ok {
			logger.Errorf("function call: %#v", c)
			logger.Fatal("invalid input")
		}

		logger.Debugf("Call tool: %s(%q, %q)", c.Tool, loc, unit)

		weather, err := getCurrentWeather(loc, unit)
		if err != nil {
			logger.Errorf("function call: %#v", c)
			logger.Fatal(err)
		}
		return llms.TextParts(schema.ChatMessageTypeHuman, weather), true
	case "finalResponse":
		resp, ok := c.Input["response"].(string)
		if !ok {
			logger.Errorf("function call: %#v", c)
			logger.Fatal("invalid input")
		}

		logger.Debugf("Call tool: %s(%q)", c.Tool, resp)
		logger.Infof("Final response: %v", resp)

		return llms.MessageContent{}, false
	default:
		panic("unreachable")
	}
}

var functions = []llms.FunctionDefinition{
	{
		Name:        "getCurrentWeather",
		Description: "Get the current weather in a given location",
		Parameters: json.RawMessage(`{
			"type": "object", 
			"properties": {
				"location": {"type": "string", "description": "The city and state, e.g. San Francisco, CA"}, 
				"unit": {"type": "string", "enum": ["celsius", "fahrenheit"]}
			}, 
			"required": ["location", "unit"]
		}`),
	},
	{
		Name:        "finalResponse",
		Description: "Provide the final response to the user query",
		Parameters: json.RawMessage(`{
			"type": "object", 
			"properties": {
				"response": {"type": "string", "description": "The final response to the user query"}
			}, 
			"required": ["response"]
		}`),
	},
}
