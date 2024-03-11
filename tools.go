package main

import (
	"github.com/charmbracelet/log"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/schema"
)

func NewTools(conf *Config) *Tools {
	return &Tools{
		conf: conf,
		log:  conf.Logger,
	}
}

type Tools struct {
	conf *Config
	log  *log.Logger
}

type FunctionDefinition struct {
	Name        string                                              `json:"name"`
	Description string                                              `json:"description"`
	Parameters  any                                                 `json:"parameters"`
	Call        func(t *Tools, c *Call) (llms.MessageContent, bool) `json:"-"`
}

func (t *Tools) execute(c *Call) (llms.MessageContent, bool) {
	var tool *FunctionDefinition

	for _, v := range functions {
		if v.Name == c.Tool {
			tool = &v
		}
	}

	if tool == nil {
		t.conf.Logger.Errorf("invalid function call: %#v", c)

		return llms.TextParts(schema.ChatMessageTypeHuman,
			"Tool does not exist. Please try again."), true
	}

	return tool.Call(t, c)
}

var functions []FunctionDefinition
