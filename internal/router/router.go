package router

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/suhasmadupuri93/llm-router/internal/cost"
	"github.com/suhasmadupuri93/llm-router/internal/provider"
)

type Strategy string

const (
	StrategyCheapest Strategy = "cheapest"
	StrategyFastest  Strategy = "fastest"
	StrategySpecific Strategy = "specific"
)

type Decision struct {
	Provider string
	Model    string
	Reason   string
}

type Stats struct {
	TotalRequests int
	TotalCostUSD  float64
	ByProvider    map[string]int
}

type Router struct {
	providers map[string]provider.Provider
	mu        sync.RWMutex
	stats     Stats
}

func New(providers ...provider.Provider) *Router {
	r := &Router{
		providers: make(map[string]provider.Provider),
		stats:     Stats{ByProvider: make(map[string]int)},
	}
	for _, p := range providers {
		r.providers[p.Name()] = p
	}
	return r
}

type RouteRequest struct {
	provider.Request
	Strategy Strategy `json:"strategy,omitempty"`
	Provider string   `json:"provider,omitempty"`
}

type RouteResponse struct {
	*provider.Response
	CostUSD     float64       `json:"cost_usd"`
	LatencyMS   int64         `json:"latency_ms"`
	Decision    Decision      `json:"decision"`
	ElapsedTime time.Duration `json:"-"`
}

func (r *Router) Route(ctx context.Context, req RouteRequest) (*RouteResponse, error) {
	decision, err := r.decide(req)
	if err != nil {
		return nil, err
	}

	p, ok := r.providers[decision.Provider]
	if !ok {
		return nil, fmt.Errorf("provider %q not registered", decision.Provider)
	}

	req.Request.Model = decision.Model

	start := time.Now()
	resp, err := p.Generate(ctx, req.Request)
	elapsed := time.Since(start)
	if err != nil {
		return nil, fmt.Errorf("generation failed: %w", err)
	}

	costUSD := cost.Estimate(resp)

	r.mu.Lock()
	r.stats.TotalRequests++
	r.stats.TotalCostUSD += costUSD
	r.stats.ByProvider[resp.Provider]++
	r.mu.Unlock()

	return &RouteResponse{
		Response:    resp,
		CostUSD:     costUSD,
		LatencyMS:   elapsed.Milliseconds(),
		Decision:    decision,
		ElapsedTime: elapsed,
	}, nil
}

// decide picks a provider based on the routing strategy.
func (r *Router) decide(req RouteRequest) (Decision, error) {
	if req.Strategy == StrategySpecific || req.Provider != "" {
		if _, ok := r.providers[req.Provider]; !ok {
			return Decision{}, fmt.Errorf("provider %q not available", req.Provider)
		}
		return Decision{
			Provider: req.Provider,
			Model:    req.Model,
			Reason:   "explicit provider selection",
		}, nil
	}

	if req.Strategy == StrategyCheapest || req.Strategy == "" {
		if _, ok := r.providers["ollama"]; ok && isShortPrompt(req.Messages) {
			return Decision{
				Provider: "ollama",
				Model:    "llama3.2",
				Reason:   "short prompt routed to free local model",
			}, nil
		}
		if _, ok := r.providers["openai"]; ok {
			return Decision{
				Provider: "openai",
				Model:    "gpt-4o-mini",
				Reason:   "cheap commercial fallback",
			}, nil
		}
	}

	if req.Strategy == StrategyFastest {
		if _, ok := r.providers["openai"]; ok {
			return Decision{
				Provider: "openai",
				Model:    "gpt-4o-mini",
				Reason:   "fastest available cloud model",
			}, nil
		}
	}

	for name := range r.providers {
		return Decision{Provider: name, Model: req.Model, Reason: "fallback"}, nil
	}
	return Decision{}, fmt.Errorf("no providers configured")
}

func isShortPrompt(msgs []provider.Message) bool {
	total := 0
	for _, m := range msgs {
		total += len(strings.Fields(m.Content))
	}
	return total < 100
}

func (r *Router) Stats() Stats {
	r.mu.RLock()
	defer r.mu.RUnlock()
	by := make(map[string]int, len(r.stats.ByProvider))
	for k, v := range r.stats.ByProvider {
		by[k] = v
	}
	return Stats{
		TotalRequests: r.stats.TotalRequests,
		TotalCostUSD:  r.stats.TotalCostUSD,
		ByProvider:    by,
	}
}
