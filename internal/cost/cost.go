package cost

import "github.com/suhasmadupuri93/llm-router/internal/provider"

// Per-million-token prices in USD. Approximate; update from provider docs.
var pricing = map[string]struct {
	InputPerM  float64
	OutputPerM float64
}{
	"openai:gpt-4o":               {InputPerM: 2.50, OutputPerM: 10.00},
	"openai:gpt-4o-mini":          {InputPerM: 0.15, OutputPerM: 0.60},
	"openai:gpt-3.5-turbo":        {InputPerM: 0.50, OutputPerM: 1.50},
	"anthropic:claude-opus-4-7":   {InputPerM: 15.00, OutputPerM: 75.00},
	"anthropic:claude-sonnet-4-6": {InputPerM: 3.00, OutputPerM: 15.00},
	"anthropic:claude-haiku-4-5-20251001": {InputPerM: 0.80, OutputPerM: 4.00},
	"ollama:llama3.2":             {InputPerM: 0, OutputPerM: 0},
	"ollama:mistral":              {InputPerM: 0, OutputPerM: 0},
	"ollama:phi3":                 {InputPerM: 0, OutputPerM: 0},
}

func Estimate(resp *provider.Response) float64 {
	key := resp.Provider + ":" + resp.Model
	p, ok := pricing[key]
	if !ok {
		return 0
	}
	return (float64(resp.InputTokens)/1_000_000)*p.InputPerM +
		(float64(resp.OutputTokens)/1_000_000)*p.OutputPerM
}
