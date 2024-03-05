# Ollama-functions

Although Ollama doesn't support function calls, we can get quite far with the `JSON` mode and some prompt engineering.

Note: I've had to change the `vendor` folder for `langchaingo`, as at the moment it doesn't support `JSON` mode.

## Running

Create a `.env` file with the following contents:

```env
WEATHERAPI_KEY=<apikey>
```

(You can create an API-key by registering here: https://www.weatherapi.com/my/)

Run:

```bash
$ go build -o weather .

$ ./weather Beijing

19:44:45 INFO Model: mistral:instruct
19:44:45 INFO Query: What is the weather like in Beijing?
19:44:46 DEBU Call tool: getCurrentWeather("Beijing", "celsius")
19:44:47 DEBU Call tool: finalResponse("The current weather in Beijing is clear with a temperature of 3 degrees Celsius.")
19:44:47 INFO Final response: The current weather in Beijing is clear with a temperature of 3 degrees Celsius.
```
