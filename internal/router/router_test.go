package router

import (
	"context"
	"testing"

	"github.com/suhasmadupuri93/llm-router/internal/provider"
)

type fakeProvider struct {
	name   string
	stream []provider.StreamChunk
}

func (f *fakeProvider) Name() string     { return f.name }
func (f *fakeProvider) Models() []string { return []string{"fake-model"} }
func (f *fakeProvider) Generate(_ context.Context, req provider.Request) (*provider.Response, error) {
	return &provider.Response{
		Content:      "fake response",
		InputTokens:  10,
		OutputTokens: 20,
		Provider:     f.name,
		Model:        req.Model,
	}, nil
}

func (f *fakeProvider) Stream(_ context.Context, _ provider.Request) (<-chan provider.StreamChunk, error) {
	out := make(chan provider.StreamChunk, len(f.stream))
	go func() {
		defer close(out)
		for _, c := range f.stream {
			out <- c
		}
	}()
	return out, nil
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

func TestRouterStreamProducesDecisionThenDeltasThenDone(t *testing.T) {
	fake := &fakeProvider{
		name: "ollama",
		stream: []provider.StreamChunk{
			{Delta: "Hello"},
			{Delta: " world"},
			{Done: true, InputTokens: 5, OutputTokens: 8},
		},
	}
	r := New(fake)

	events, err := r.Stream(context.Background(), RouteRequest{
		Request: provider.Request{
			Messages: []provider.Message{{Role: "user", Content: "hi"}},
		},
		Strategy: StrategyCheapest,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var collected []StreamEvent
	for ev := range events {
		collected = append(collected, ev)
	}

	if len(collected) < 4 {
		t.Fatalf("expected at least 4 events, got %d", len(collected))
	}
	if collected[0].Decision == nil {
		t.Errorf("expected first event to carry decision")
	}
	if collected[1].Delta != "Hello" {
		t.Errorf("expected first delta 'Hello', got %q", collected[1].Delta)
	}
	final := collected[len(collected)-1]
	if !final.Done {
		t.Errorf("expected last event Done=true")
	}
	if final.OutputTokens != 8 {
		t.Errorf("expected 8 output tokens, got %d", final.OutputTokens)
	}
}

func TestRouterStreamRejectsNonStreamingProvider(t *testing.T) {
	type nonStreamProvider struct{ fakeProvider }
	// The embedded fakeProvider already has Stream, so we use a different approach:
	// build a provider that explicitly does NOT satisfy Streamer.
	r := New(&nonStreamingProvider{name: "x"})

	_, err := r.Stream(context.Background(), RouteRequest{
		Request:  provider.Request{Messages: []provider.Message{{Role: "user", Content: "hi"}}},
		Strategy: StrategySpecific,
		Provider: "x",
	})
	if err == nil {
		t.Fatal("expected error for non-streaming provider")
	}
}

type nonStreamingProvider struct{ name string }

func (n *nonStreamingProvider) Name() string     { return n.name }
func (n *nonStreamingProvider) Models() []string { return nil }
func (n *nonStreamingProvider) Generate(_ context.Context, _ provider.Request) (*provider.Response, error) {
	return &provider.Response{Provider: n.name}, nil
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
