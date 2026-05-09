package config

import (
	"os"
)

type Config struct {
	Port            string
	OpenAIKey       string
	AnthropicKey    string
	OllamaBaseURL   string
	EnableOllama    bool
	EnableOpenAI    bool
	EnableAnthropic bool
}

func Load() *Config {
	cfg := &Config{
		Port:          getenv("PORT", "8080"),
		OpenAIKey:     os.Getenv("OPENAI_API_KEY"),
		AnthropicKey:  os.Getenv("ANTHROPIC_API_KEY"),
		OllamaBaseURL: getenv("OLLAMA_BASE_URL", "http://localhost:11434"),
	}
	cfg.EnableOpenAI = cfg.OpenAIKey != ""
	cfg.EnableAnthropic = cfg.AnthropicKey != ""
	cfg.EnableOllama = getenv("ENABLE_OLLAMA", "true") == "true"
	return cfg
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
