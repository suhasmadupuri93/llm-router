package main

import (
	"log"
	"net/http"

	"github.com/suhasmadupuri93/llm-router/internal/config"
	"github.com/suhasmadupuri93/llm-router/internal/provider"
	"github.com/suhasmadupuri93/llm-router/internal/router"
	"github.com/suhasmadupuri93/llm-router/internal/server"
)

func main() {
	cfg := config.Load()

	var providers []provider.Provider
	if cfg.EnableOpenAI {
		providers = append(providers, provider.NewOpenAI(cfg.OpenAIKey))
		log.Println("registered: openai")
	}
	if cfg.EnableAnthropic {
		providers = append(providers, provider.NewAnthropic(cfg.AnthropicKey))
		log.Println("registered: anthropic")
	}
	if cfg.EnableOllama {
		providers = append(providers, provider.NewOllama(cfg.OllamaBaseURL))
		log.Println("registered: ollama")
	}
	if len(providers) == 0 {
		log.Fatal("no providers configured — set OPENAI_API_KEY, ANTHROPIC_API_KEY, or run Ollama")
	}

	r := router.New(providers...)
	srv := server.New(r)

	addr := ":" + cfg.Port
	log.Printf("llm-router listening on %s", addr)
	if err := http.ListenAndServe(addr, srv.Routes()); err != nil {
		log.Fatal(err)
	}
}
