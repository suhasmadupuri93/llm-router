.PHONY: build test lint run clean docker-build docker-up docker-down

BINARY=llm-router
BUILD_DIR=bin

build:
	go build -o $(BUILD_DIR)/$(BINARY) ./cmd/router/

test:
	go test -v -race -count=1 ./...

lint:
	golangci-lint run ./...

run: build
	./$(BUILD_DIR)/$(BINARY)

clean:
	rm -rf $(BUILD_DIR)

docker-build:
	docker build -t $(BINARY):latest -f deployments/Dockerfile .

docker-up:
	docker-compose -f deployments/docker-compose.yml up -d

docker-down:
	docker-compose -f deployments/docker-compose.yml down

# Smoke test against running router.
smoke:
	curl -s http://localhost:8080/healthz | jq .
	curl -s -X POST http://localhost:8080/v1/generate \
		-H "Content-Type: application/json" \
		-d '{"strategy":"cheapest","messages":[{"role":"user","content":"hi"}]}' | jq .
	curl -s http://localhost:8080/stats | jq .
