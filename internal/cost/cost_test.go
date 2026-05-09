package cost

import (
	"testing"

	"github.com/suhasmadupuri93/llm-router/internal/provider"
)

func TestEstimateOpenAIMini(t *testing.T) {
	resp := &provider.Response{
		Provider:     "openai",
		Model:        "gpt-4o-mini",
		InputTokens:  1_000_000,
		OutputTokens: 1_000_000,
	}
	got := Estimate(resp)
	want := 0.15 + 0.60
	if got != want {
		t.Errorf("expected %f, got %f", want, got)
	}
}

func TestEstimateOllamaIsFree(t *testing.T) {
	resp := &provider.Response{
		Provider:     "ollama",
		Model:        "llama3.2",
		InputTokens:  10_000_000,
		OutputTokens: 10_000_000,
	}
	if got := Estimate(resp); got != 0 {
		t.Errorf("expected 0 for ollama, got %f", got)
	}
}

func TestEstimateUnknownModelReturnsZero(t *testing.T) {
	resp := &provider.Response{
		Provider:     "unknown",
		Model:        "unknown",
		InputTokens:  100,
		OutputTokens: 100,
	}
	if got := Estimate(resp); got != 0 {
		t.Errorf("expected 0 for unknown model, got %f", got)
	}
}
