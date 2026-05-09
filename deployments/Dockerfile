FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /llm-router ./cmd/router/

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /llm-router /usr/local/bin/llm-router
EXPOSE 8080
ENTRYPOINT ["llm-router"]
