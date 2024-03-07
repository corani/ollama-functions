package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	env "github.com/caarlos0/env/v10"
	"github.com/charmbracelet/log"
	"github.com/joho/godotenv"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/ollama"
	"github.com/tmc/langchaingo/schema"
)

var logger *log.Logger

type Config struct {
	WeatherAPI string `env:"WEATHERAPI_KEY"`
	Model      string `env:"MODEL"`
}

func main() {
	conf := &Config{
		Model: "mistral:instruct",
	}

	logger = log.NewWithOptions(os.Stderr, log.Options{
		ReportTimestamp: true,
		TimeFormat:      time.TimeOnly,
		Level:           log.DebugLevel,
	})

	if err := godotenv.Load(); err != nil {
		logger.Fatal("Error loading .env file")
	}
	if err := env.Parse(conf); err != nil {
		logger.Error(err)
	}

	tools := &Tools{conf}

	location := "Beijing"
	if len(os.Args) > 1 {
		location = os.Args[1]
	}

	userQuery := fmt.Sprintf("What is the weather like in %s?", location)

	llm, err := ollama.New(
		ollama.WithModel(conf.Model),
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

	logger.Infof("Model: %v", conf.Model)
	logger.Infof("Query: %v", userQuery)

	for errors := 0; errors < 10; {
		resp, err := llm.GenerateContent(ctx, msgs)
		if err != nil {
			logger.Fatal(err)
		}

		choice1 := resp.Choices[0]
		msgs = append(msgs, llms.TextParts(schema.ChatMessageTypeAI, choice1.Content))

		if c := unmarshalCall(choice1.Content); c != nil {
			msg, ok := tools.execute(c)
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
