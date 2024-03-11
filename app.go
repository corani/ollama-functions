package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/schema"
)

type App struct {
	conf      *Config
	tools     *Tools
	userQuery string
	history   []llms.MessageContent
	errors    int
}

func NewApp() *App {
	conf := LoadConfig()

	location := "Beijing"
	if len(os.Args) > 1 {
		location = os.Args[1]
	}

	userQuery := fmt.Sprintf("What is the weather like in %s?", location)

	app := &App{
		conf:      conf,
		tools:     NewTools(conf),
		userQuery: userQuery,
	}

	app.push(llms.TextParts(schema.ChatMessageTypeSystem,
		app.systemMessage()))
	app.push(llms.TextParts(schema.ChatMessageTypeHuman,
		"Prefer metric units over imperial ones."))
	app.push(llms.TextParts(schema.ChatMessageTypeHuman,
		userQuery))

	return app
}

func (a *App) banner() {
	a.conf.Logger.Infof("Model: %v", a.conf.Model)
	a.conf.Logger.Infof("Query: %v", a.userQuery)
}

func (a *App) push(msg llms.MessageContent) {
	a.conf.Logger.Debug("push history", "pos", len(a.history), "role", msg.Role, "contents", msg.Parts)

	a.history = append(a.history, msg)
}

func (a *App) systemMessage() string {
	bs, err := json.Marshal(a.tools.functions)
	if err != nil {
		a.conf.Logger.Fatal(err)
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

func (a *App) handle(input string) bool {
	a.push(llms.TextParts(schema.ChatMessageTypeAI, input))

	if c := a.unmarshalCall(input); c != nil {
		msg, ok := a.tools.execute(c)
		if ok {
			a.push(msg)
		}

		return ok
	} else {
		a.conf.Logger.Infof("Not a call: %v", input)
		a.push(llms.TextParts(schema.ChatMessageTypeHuman,
			"Sorry, I don't understand. Please try again."))

		a.errors++

		return a.errors < 10
	}
}

type Call struct {
	Tool  string         `json:"tool"`
	Input map[string]any `json:"tool_input"`
}

func (a *App) unmarshalCall(input string) *Call {
	var c Call

	if err := json.Unmarshal([]byte(input), &c); err == nil && c.Tool != "" {
		return &c
	} else {
		a.conf.Logger.Error("unmarshal", "err", err, "call", c)
	}

	return nil
}
