package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"go.codycody31.dev/gobullmq"
)

func main() {
	ctx := context.Background()

	// Create Redis client
	queueClient := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:6379",
		DB:   0,
	})

	// Test Redis connection
	if err := queueClient.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	fmt.Println("✅ Connected to Redis successfully")

	// Create queue
	queue, err := gobullmq.NewQueue(ctx, "webhook", queueClient,
		gobullmq.WithKeyPrefix("bull"),
	)
	if err != nil {
		log.Fatalf("Failed to create queue: %v", err)
	}
	fmt.Println("✅ Queue 'webhook' created successfully")

	// Send messages periodically
	for i := 1; i <= 5; i++ {
		// Define job data
		jobData := map[string]interface{}{
			"id":        i,
			"message":   fmt.Sprintf("Webhook notification #%d from Go", i),
			"timestamp": time.Now().Format(time.RFC3339),
			"data": map[string]interface{}{
				"event": "user.created",
				"userId": 1000 + i,
			},
		}

		// Add job to queue
		job, err := queue.Add(ctx, "webhook-event", jobData,
			gobullmq.AddWithPriority(1),
		)
		if err != nil {
			log.Printf("❌ Failed to add job: %v", err)
			continue
		}

		fmt.Printf("📤 Sent job #%d with ID: %s\n", i, job.Id)
		time.Sleep(2 * time.Second)
	}

	fmt.Println("\n✅ All messages sent successfully!")
	fmt.Println("The NestJS consumer should now process these jobs.")
}

