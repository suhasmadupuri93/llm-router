# LLM Router

A Go-based inference gateway that routes requests across **OpenAI**, **Anthropic Claude**, and **Ollama** (local) — with per-call cost tracking and pluggable routing strategies.

Designed for teams who want to cut LLM spend without locking into a single provider. Send your traffic here; the router decides where it goes based on cost, latency, or explicit hints.

## Why

I built this because at scale, hitting GPT-4 or Claude Opus for every request is wasteful. Most "classification" or "extraction" workloads run fine on a 7B model running locally. This gateway makes it trivial to:

- Run high-volume / short prompts on **Ollama** (free, local)
- Reserve **Claude / GPT-4** for complex reasoning
- Track exact USD spend per request
- Swap providers without touching downstream code

## Features

- **Provider-agnostic interface** — add a new LLM in ~50 lines of Go
- **Routing strategies** — `cheapest`, `fastest`, `specific` (extensible)
- **Cost engine** — per-million-token pricing for every supported model
- **Stats endpoint** — total requests, cost, breakdown by provider
- **Zero dependencies** — pure stdlib, just `go build` and run

## Quick Start

```bash
# Option A — local with Ollama only (no API keys needed)
ollama serve &
ollama pull llama3.2
make run

# Option B — full stack via docker-compose
export OPENAI_API_KEY=sk-...
export ANTHROPIC_API_KEY=sk-ant-...
make docker-up
```

Then:
```bash
curl -X POST http://localhost:8080/v1/generate \
  -H "Content-Type: application/json" \
  -d '{
    "strategy": "cheapest",
    "messages": [{"role": "user", "content": "Summarize: Go is a language."}]
  }'
```

Response includes the **decision** the router made and the **estimated cost**:
```json
{
  "content": "Go is a programming language...",
  "input_tokens": 10,
  "output_tokens": 18,
  "provider": "ollama",
  "model": "llama3.2",
  "cost_usd": 0,
  "latency_ms": 423,
  "decision": {
    "provider": "ollama",
    "model": "llama3.2",
    "reason": "short prompt routed to free local model"
  }
}
```

## Endpoints

| Method | Path | Purpose |
|--------|------|---------|
| `GET`  | `/healthz` | Liveness check |
| `GET`  | `/stats`   | Request counts and total cost |
| `POST` | `/v1/generate` | Route an inference request (synchronous) |
| `POST` | `/v1/stream`   | Route + stream tokens via Server-Sent Events |

### Streaming example

```bash
curl -N -X POST http://localhost:8080/v1/stream \
  -H "Content-Type: application/json" \
  -d '{"strategy":"cheapest","messages":[{"role":"user","content":"Write a haiku"}]}'
```

You'll receive SSE events: first the routing `decision`, then a stream of `delta` chunks, then a final `done` event with token usage and cost. All three providers (OpenAI, Anthropic, Ollama) implement the `Streamer` interface, and the router transparently fans the upstream stream out to the client.

## Project Structure

```
cmd/router/          → HTTP server entrypoint
internal/provider/   → OpenAI, Anthropic, Ollama clients
internal/router/     → Routing logic and strategies
internal/cost/       → Per-model pricing and cost estimation
internal/server/     → HTTP handlers
internal/config/     → Env-based configuration
deployments/         → Dockerfile, docker-compose
```

## Testing

```bash
make test    # unit tests (no API keys needed — uses fakes)
make lint    # golangci-lint
make smoke   # curl round-trip against running router
```

## Roadmap

- [x] Streaming responses (SSE) — OpenAI, Anthropic, Ollama
- [ ] Per-tenant rate limiting and budgets
- [ ] Prometheus metrics endpoint
- [ ] Fallback chains (try cheapest, fall back to OpenAI on error)
- [ ] Prompt caching layer (Redis)
- [ ] Python FastAPI sidecar for prompt evaluation harness

## License

MIT
