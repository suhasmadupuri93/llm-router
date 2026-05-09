package router

import (
	"context"
	"testing"

	"github.com/suhasmadupuri93/llm-router/internal/provider"
)

type fakeProvider struct {
	name string
}

func (f *fakeProvider) Name() string         { return f.name }
func (f *fakeProvider) Models() []string     { return []string{"fake-model"} }
func (f *fakeProvider) Generate(_ context.Context, req provider.Request) (*provider.Response, error) {
	return &provider.Response{
		Content:      "fake response",
		InputTokens:  10,
		OutputTokens: 20,
		Provider:     f.name,
		Model:        req.Model,
	}, nil
}

func TestRouterCheapestStrategyRoutesShortPromptToOllama(t *testing.T) {
	r := New(&fakeProvider{name: "ollama"}, &fakeProvider{name: "openai"})

	resp, err := r.Route(context.Background(), RouteRequest{
		Request: provider.Request{
			Messages: []provider.Message{{Role: "user", Content: "hi"}},
		},
		Strategy: StrategyCheapest,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Decision.Provider != "ollama" {
		t.Errorf("expected ollama, got %s", resp.Decision.Provider)
	}
}

func TestRouterSpecificStrategyHonorsExplicitProvider(t *testing.T) {
	r := New(&fakeProvider{name: "ollama"}, &fakeProvider{name: "openai"})

	resp, err := r.Route(context.Background(), RouteRequest{
		Request: provider.Request{
			Model:    "gpt-4o",
			Messages: []provider.Message{{Role: "user", Content: "test"}},
		},
		Strategy: StrategySpecific,
		Provider: "openai",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Decision.Provider != "openai" {
		t.Errorf("expected openai, got %s", resp.Decision.Provider)
	}
}

func TestRouterTracksStats(t *testing.T) {
	r := New(&fakeProvider{name: "ollama"})

	for i := 0; i < 3; i++ {
		_, err := r.Route(context.Background(), RouteRequest{
			Request: provider.Request{
				Messages: []provider.Message{{Role: "user", Content: "x"}},
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	stats := r.Stats()
	if stats.TotalRequests != 3 {
		t.Errorf("expected 3 requests, got %d", stats.TotalRequests)
	}
	if stats.ByProvider["ollama"] != 3 {
		t.Errorf("expected 3 ollama calls, got %d", stats.ByProvider["ollama"])
	}
}
