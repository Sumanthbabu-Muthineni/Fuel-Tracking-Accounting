package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"diesel-tally-system/pkg/models"

	"github.com/redis/go-redis/v9"
)

const (
	QueueName = "diesel_sync_queue"
)

type RedisQueue struct {
	client *redis.Client
}

func New(addr, password string) (*RedisQueue, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           0,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		MinIdleConns: 5,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &RedisQueue{client: client}, nil
}

func (q *RedisQueue) Close() error {
	return q.client.Close()
}

func (q *RedisQueue) Enqueue(ctx context.Context, msg *models.QueueMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	if err := q.client.RPush(ctx, QueueName, data).Err(); err != nil {
		return fmt.Errorf("failed to enqueue message: %w", err)
	}

	return nil
}

func (q *RedisQueue) Dequeue(ctx context.Context) (*models.QueueMessage, error) {
	result, err := q.client.BLPop(ctx, 0, QueueName).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to dequeue message: %w", err)
	}

	if len(result) < 2 {
		return nil, fmt.Errorf("invalid redis response")
	}

	var msg models.QueueMessage
	if err := json.Unmarshal([]byte(result[1]), &msg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal message: %w", err)
	}

	return &msg, nil
}

func (q *RedisQueue) GetQueueLength(ctx context.Context) (int64, error) {
	length, err := q.client.LLen(ctx, QueueName).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get queue length: %w", err)
	}
	return length, nil
}

func (q *RedisQueue) Ping(ctx context.Context) error {
	return q.client.Ping(ctx).Err()
}
