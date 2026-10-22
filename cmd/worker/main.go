package main

import (
	"context"
	"encoding/json"
	"log"
	"math/rand"
	"os"
	"time"

	"workflow-engine/internal/database"
	"workflow-engine/internal/queue"
)

func main() {
	rand.Seed(time.Now().UnixNano())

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

	msgs, err := rmq.Consume()
	if err != nil {
		log.Fatalf("Failed to register a consumer: %v", err)
	}

	log.Println("Worker started. Waiting for tasks...")

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			var payload queue.TaskPayload
			err := json.Unmarshal(d.Body, &payload)
			if err != nil {
				log.Printf("Error decoding message: %v", err)
				d.Nack(false, false)
				continue
			}

			ctx := context.Background()
			if err := database.UpdateTaskStatus(ctx, db, payload.TaskID, "running"); err != nil {
				log.Printf("Task %d: failed to mark as running: %v", payload.TaskID, err)
			}

			log.Printf("Processing Task %d...", payload.TaskID)
			time.Sleep(time.Duration(2+rand.Intn(3)) * time.Second)

			var resultErr error
			if rand.Float32() < 0.10 {
				log.Printf("Task %d FAILED.", payload.TaskID)
				resultErr = database.UpdateTaskAndDescendantsStatus(ctx, db, payload.TaskID, "failed")
			} else {
				log.Printf("Task %d COMPLETED.", payload.TaskID)
				resultErr = database.UpdateTaskStatus(ctx, db, payload.TaskID, "completed")
			}

			// the result must reach the database, otherwise the task would hang in "running":
			// requeue the message so another attempt can record it
			if resultErr != nil {
				log.Printf("Task %d: failed to save result, requeueing: %v", payload.TaskID, resultErr)
				d.Nack(false, true)
				continue
			}

			d.Ack(false)
		}
	}()

	<-forever
}
