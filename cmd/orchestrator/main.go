package main

import (
	"context"
	"log"
	"os"
	"time"

	"workflow-engine/internal/database"
	"workflow-engine/internal/queue"

	"github.com/jmoiron/sqlx"
)

func main() {
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://user:password@localhost:5432/workflow"
	}

	rmqURL := os.Getenv("RMQ_URL")
	if rmqURL == "" {
		rmqURL = "amqp://user:password@localhost:5672/"
	}

	db, err := database.Connect(dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	rmq, err := queue.Connect(rmqURL, "task_queue")
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer rmq.Close()

	log.Println("Orchestrator started...")

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		processPendingTasks(db, rmq)
	}
}

func processPendingTasks(db *sqlx.DB, rmq *queue.RabbitMQ) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		log.Printf("Failed to begin transaction: %v", err)
		return
	}
	defer tx.Rollback()

	tasks, err := database.FetchPendingTasksReadyToRun(ctx, db, 10)
	if err != nil {
		log.Printf("Failed to fetch pending tasks: %v", err)
		return
	}

	if len(tasks) == 0 {
		return
	}

	for _, task := range tasks {
		err := database.UpdateTaskStatus(ctx, tx, task.ID, "queued")
		if err != nil {
			log.Printf("Failed to update task %d status to queued: %v", task.ID, err)
			continue
		}

		err = rmq.Publish(task.ID)
		if err != nil {
			log.Printf("Failed to publish task %d to queue: %v", task.ID, err)
			continue
		}
		log.Printf("Task %d (%s) queued successfully.", task.ID, task.Name)
	}

	if err := tx.Commit(); err != nil {
		log.Printf("Failed to commit transaction: %v", err)
	}
}
