# Dependency Task Orchestrator

**[English](README.md)** | **[Русский](README.ru.md)**

[![CI](https://github.com/disorki/Dependency-Task-Orchestrator/actions/workflows/ci.yml/badge.svg)](https://github.com/disorki/Dependency-Task-Orchestrator/actions/workflows/ci.yml)

Движок выполнения задач по графу зависимостей (DAG). Задача запускается только после того, как завершены все её родители. Бэкенд — три сервиса на Go, состояние хранится в PostgreSQL, задачи раздаются воркерам через RabbitMQ, граф редактируется и отслеживается во фронтенде на Vue Flow.

## Архитектура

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

| Сервис | Что делает |
|--------|------------|
| `cmd/api` | REST API на Gin: задачи, зависимости, ручное завершение, провал и сброс, демо-граф |
| `cmd/orchestrator` | Раз в 2 секунды берёт готовые к запуску задачи, переводит их в `queued` и публикует в очередь |
| `cmd/worker` | Читает очередь с ручным ack, выполняет задачу (имитация с 10% отказов), записывает результат |

## Как это устроено

- **Выбор готовых задач.** Один запрос находит `pending`-задачи, у которых нет незавершённых родителей (`NOT EXISTS` по таблице зависимостей), и блокирует их через `FOR UPDATE SKIP LOCKED` внутри транзакции. Несколько оркестраторов могут работать параллельно: строки, взятые одним, другие пропускают, и задача не попадает в очередь дважды.
- **Каскадный сброс и провал.** Сброс или провал задачи распространяется на всех потомков одним рекурсивным CTE (`WITH RECURSIVE`), без обхода графа в приложении.
- **Защита от циклов.** Новая зависимость проверяется до вставки: если родитель достижим из ребёнка, API отвечает `409 Conflict`. Проверка и вставка идут в одной транзакции под блокировкой таблицы, поэтому два параллельных запроса не могут вместе замкнуть цикл.
- **Доставка.** Очередь и сообщения durable, воркер подтверждает сообщение только после записи результата.

## Стек

Go, Gin, sqlx, pgx, PostgreSQL, RabbitMQ (amqp091-go), Vue 3, Vite, Pinia, Vue Flow, Docker Compose, GitHub Actions.

## Запуск

Нужны Docker и Docker Compose.

```bash
docker compose up --build -d
```

Интерфейс: `http://localhost:3200`. Кнопка **Generate Flow** создаёт демо-граф (приготовление кофе).

## Тесты

```bash
go test ./...                                   # unit-тесты (проверка графа)
TEST_DB_URL=postgres://user:password@localhost:5432/workflow?sslmode=disable \
  go test ./...                                 # плюс интеграционные тесты на PostgreSQL
```

Интеграционные тесты проверяют выбор готовых задач, поведение `SKIP LOCKED` при двух конкурирующих транзакциях, каскадный сброс и отказ на циклических зависимостях. В CI они гоняются против PostgreSQL 16 с `-race`.
