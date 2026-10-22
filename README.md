# Dependency Task Orchestrator

**[English](README.md)** | **[Русский](README.ru.md)**

[![CI](https://github.com/disorki/Dependency-Task-Orchestrator/actions/workflows/ci.yml/badge.svg)](https://github.com/disorki/Dependency-Task-Orchestrator/actions/workflows/ci.yml)

A workflow engine that runs tasks according to a dependency graph (DAG): a task starts only after all of its parents have completed. The backend is three Go services, state lives in PostgreSQL, work is handed to workers through RabbitMQ, and the graph is edited and monitored in a Vue Flow frontend.

## Architecture

```mermaid
flowchart LR
    UI[Vue Flow UI] -->|REST| API[api]
    API --> PG[(PostgreSQL)]
    ORCH[orchestrator] -->|SELECT ... FOR UPDATE SKIP LOCKED| PG
    ORCH -->|task_id| MQ[[RabbitMQ task_queue]]
    MQ --> W1[worker]
    MQ --> W2[worker]
    W1 -->|running / completed / failed| PG
    W2 --> PG
```

| Service | Responsibility |
|---------|----------------|
| `cmd/api` | Gin REST API: tasks, dependencies, manual complete / fail / reset, demo graph |
| `cmd/orchestrator` | Every 2 seconds picks tasks that are ready to run, marks them `queued` and publishes them |
| `cmd/worker` | Consumes the queue with manual ack, runs the task (simulated, 10% failure rate), records the result |

## How it works

- **Picking ready tasks.** A single query finds `pending` tasks with no unfinished parents (`NOT EXISTS` over the dependency table) and locks them with `FOR UPDATE SKIP LOCKED` inside a transaction. Several orchestrators can run side by side: rows taken by one are skipped by the others, so a task is never queued twice.
- **Cascading reset and failure.** Resetting or failing a task propagates to every descendant through one recursive CTE (`WITH RECURSIVE`), with no graph walk in application code.
- **Cycle protection.** A new dependency is checked before insert: if the parent is reachable from the child, the API answers `409 Conflict`. The check and the insert share one transaction under a table lock, so two concurrent requests cannot close a cycle together.
- **Delivery.** The queue and messages are durable; a worker acks a message only after the result is written.

## Stack

Go, Gin, sqlx, pgx, PostgreSQL, RabbitMQ (amqp091-go), Vue 3, Vite, Pinia, Vue Flow, Docker Compose, GitHub Actions.

## Running

Requires Docker and Docker Compose.

```bash
docker compose up --build -d
```

UI: `http://localhost:3200`. The **Generate Flow** button seeds a demo graph (making coffee).

## Tests

```bash
go test ./...                                   # unit tests (graph validation)
TEST_DB_URL=postgres://user:password@localhost:5432/workflow?sslmode=disable \
  go test ./...                                 # plus integration tests against PostgreSQL
```

The integration tests cover ready-task selection, `SKIP LOCKED` behaviour with two competing transactions, cascading reset and rejection of cyclic dependencies. CI runs them against PostgreSQL 16 with `-race`.
