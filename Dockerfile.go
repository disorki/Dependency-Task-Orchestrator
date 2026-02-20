FROM golang:alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o /app/bin/orchestrator ./cmd/orchestrator
RUN go build -o /app/bin/worker ./cmd/worker
RUN go build -o /app/bin/api ./cmd/api

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/bin/orchestrator ./orchestrator
COPY --from=builder /app/bin/worker ./worker
COPY --from=builder /app/bin/api ./api
