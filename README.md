# Dependency Task Orchestrator (Workflow Engine)

**[English](README.md)** | **[Русский](README.ru.md)**

A distributed workflow engine that executes tasks based on a Directed Acyclic Graph (DAG) of dependencies. It features a scalable microservice backend in Go, a robust RabbitMQ message queue, a PostgreSQL database for state tracking, and a premium reactive Vue.js frontend for monitoring and interacting with the task graph.

## Features

- **DAG Execution** — Tasks are orchestrated and executed strictly following dependency rules.
- **Microservice Architecture** — Independent Go services for API handling, Orchestration, and Worker execution.
- **Real-time Reactivity** — Vue Flow frontend automatically polls and visualizes state changes in real-time.
- **Premium UI** — Dark-mode header, animated modal dialogues, and sleek node cards with status indicators.
- **Interactive Control:**
   - Add new tasks and dependencies directly on the canvas.
   - Manually Force Complete or Force Fail tasks.
   - Reset tasks with automatic cascading reset of all downstream dependents.
- **Auto-Seeding** — One-click generation of a demonstration workflow (Coffee Making Process).

## Architecture

| Component | Technology |
|-----------|-----------|
| Backend | Go, Gin, sqlx |
| Database | PostgreSQL |
| Message Broker | RabbitMQ |
| Frontend | Vue 3, Vite, Pinia, Vue Flow |
| Containerization | Docker, Docker Compose |

## Getting Started

Prerequisites: Docker and Docker Compose.

1. Clone the repository and navigate to the root directory.
2. Start all services:
   ```bash
   docker-compose up --build -d
   ```
3. Open the UI: `http://localhost:3200`
4. Click **Generate Flow** to seed the initial DAG.
