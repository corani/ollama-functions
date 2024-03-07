package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/schema"
)

// see https://www.weatherapi.com/api-explorer.aspx
type Weather struct {
	Location struct {
		Name    string `json:"name"`
		Country string `json:"country"`
	} `json:"location"`
	Current struct {
		TempC     float64 `json:"temp_c"`
		TempF     float64 `json:"temp_f"`
		Condition struct {
			Text string `json:"text"`
		} `json:"condition"`
	} `json:"current"`
}

type Tools struct {
	conf *Config
}

func (t *Tools) validCall(name string) bool {
	for _, v := range functions {
		if v.Name == name {
			return true
		}
	}

	return false
}

func (t *Tools) execute(c *Call) (llms.MessageContent, bool) {
	if !t.validCall(c.Tool) {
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

		weather, err := t.getCurrentWeather(loc, unit)
		if err != nil {
			logger.Errorf("function call: %#v", c)
			logger.Fatal(err)
		}
		return llms.TextParts(schema.ChatMessageTypeHuman, weather), true
	case "finalResponse":
		text, ok := c.Input["response"].(string)
		if !ok {
			logger.Errorf("function call: %#v", c)
			logger.Fatal("invalid input")
		}

		logger.Debugf("Call tool: %s(%q)", c.Tool, text)
		t.finalResponse(text)

		return llms.MessageContent{}, false
	default:
		panic("unreachable")
	}
}

func (t *Tools) getCurrentWeather(location string, unit string) (string, error) {
	if t.conf.WeatherAPI == "" {
		return "", fmt.Errorf("please set WEATHERAPI_KEY before use")
	}

	endpoint := fmt.Sprintf(
		"http://api.weatherapi.com/v1/current.json?key=%s&q=%s&aqi=no",
		t.conf.WeatherAPI, url.QueryEscape(location),
	)
	res, err := http.Get(endpoint)
	if err != nil {
		logger.Fatal(err)
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		bs, err := io.ReadAll(res.Body)
		if err != nil {
			return "", err
		}

		return "", fmt.Errorf("Weather API not available: code=%v, body=%v", res.StatusCode, string(bs))
	}

	var weather Weather
	if err := json.NewDecoder(res.Body).Decode(&weather); err != nil {
		logger.Fatal(err)
	}

	weatherInfo := map[string]any{
		"location":  location,
		"condition": weather.Current.Condition.Text,
	}

	switch unit {
	case "fahrenheit":
		weatherInfo["temperature"] = weather.Current.TempF
		weatherInfo["unit"] = "fahrenheit"
	default:
		weatherInfo["temperature"] = weather.Current.TempC
		weatherInfo["unit"] = "celcius"
	}

	b, err := json.Marshal(weatherInfo)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (t *Tools) finalResponse(text string) {
	logger.Infof("Final response: %v", text)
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
