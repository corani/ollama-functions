package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
)

var apikey = os.Getenv("WEATHERAPI_KEY")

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

func getCurrentWeather(location string, unit string) (string, error) {
	endpoint := fmt.Sprintf(
		"http://api.weatherapi.com/v1/current.json?key=%s&q=%s&aqi=no",
		apikey, url.QueryEscape(location),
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
