package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"diesel-tally-system/pkg/config"
	"diesel-tally-system/pkg/db"
	"diesel-tally-system/pkg/models"
	"diesel-tally-system/pkg/queue"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	database, err := db.New(cfg.GetPostgresConnString())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	redisQueue, err := queue.New(cfg.GetRedisAddr(), cfg.RedisPassword)
	if err != nil {
		log.Fatalf("Failed to connect to redis: %v", err)
	}
	defer redisQueue.Close()

	ctx := context.Background()

	limit := 1000
	if len(os.Args) > 1 {
		fmt.Sscanf(os.Args[1], "%d", &limit)
	}

	log.Printf("Fetching up to %d pending transactions...", limit)

	transactions, err := database.GetPendingTransactions(ctx, limit)
	if err != nil {
		log.Fatalf("Failed to get pending transactions: %v", err)
	}

	log.Printf("Found %d pending transactions", len(transactions))

	for i, tx := range transactions {
		msg := &models.QueueMessage{
			ID:     tx.ID.String(),
			ZohoID: tx.ZohoRecordID,
			Type:   tx.TransactionType,
			Liters: tx.QuantityLiters,
			Date:   tx.DateTime.Format("2006-01-02T15:04:05Z"),
		}

		if err := redisQueue.Enqueue(ctx, msg); err != nil {
			log.Printf("Failed to enqueue transaction %s: %v", tx.ID, err)
			continue
		}

		log.Printf("[%d/%d] Enqueued transaction %s (Zoho: %s)", i+1, len(transactions), tx.ID, tx.ZohoRecordID)
	}

	queueLen, _ := redisQueue.GetQueueLength(ctx)
	log.Printf("Done! Queue length: %d", queueLen)

	data, _ := json.MarshalIndent(map[string]interface{}{
		"replayed":     len(transactions),
		"queue_length": queueLen,
	}, "", "  ")
	fmt.Println(string(data))
}
