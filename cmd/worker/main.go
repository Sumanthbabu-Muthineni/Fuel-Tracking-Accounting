package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"diesel-tally-system/pkg/config"
	"diesel-tally-system/pkg/db"
	"diesel-tally-system/pkg/models"
	"diesel-tally-system/pkg/queue"
	"diesel-tally-system/pkg/tally"

	"github.com/google/uuid"
)

type Worker struct {
	cfg         *config.Config
	db          *db.DB
	queue       *queue.RedisQueue
	tallyClient *tally.Client
}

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

	tallyClient := tally.NewClient(cfg.GetTallyURL())

	worker := &Worker{
		cfg:         cfg,
		db:          database,
		queue:       redisQueue,
		tallyClient: tallyClient,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	mockMode := os.Getenv("MOCK_MODE") == "true"
	if mockMode {
		log.Println("Worker starting in MOCK MODE (no Tally connection required)...")
		voucherDir := os.Getenv("VOUCHER_DIR")
		if voucherDir == "" {
			voucherDir = "/tmp/vouchers"
		}
		log.Printf("Mock vouchers will be saved to: %s", voucherDir)
	} else {
		log.Println("Worker starting...")
		log.Printf("Tally endpoint: %s", cfg.GetTallyURL())
	}

	go worker.Run(ctx)

	<-quit
	log.Println("Worker shutting down...")
	cancel()
	time.Sleep(2 * time.Second)
	log.Println("Worker stopped")
}

func (w *Worker) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			if err := w.processNext(ctx); err != nil {
				log.Printf("Error processing message: %v", err)
				time.Sleep(5 * time.Second)
			}
		}
	}
}

func (w *Worker) processNext(ctx context.Context) error {
	msg, err := w.queue.Dequeue(ctx)
	if err != nil {
		return err
	}

	log.Printf("Processing transaction: %s (Zoho: %s)", msg.ID, msg.ZohoID)

	txID, err := uuid.Parse(msg.ID)
	if err != nil {
		log.Printf("Invalid transaction ID: %s", msg.ID)
		return err
	}

	tx, err := w.db.GetTransactionByID(ctx, txID)
	if err != nil {
		log.Printf("Failed to get transaction: %v", err)
		w.logSyncError(ctx, txID, err, 0)
		return err
	}

	voucherNo, err := w.tallyClient.SendVoucher(ctx, tx)
	if err != nil {
		log.Printf("Failed to send voucher to Tally: %v", err)
		w.logSyncError(ctx, txID, err, 1)

		if w.isRetryableError(err) {
			log.Printf("Retrying transaction: %s", msg.ID)
			time.Sleep(2 * time.Second)
			if retryErr := w.queue.Enqueue(ctx, msg); retryErr != nil {
				log.Printf("Failed to re-enqueue message: %v", retryErr)
			}
		} else {
			if updateErr := w.db.UpdateTransactionStatus(ctx, txID, models.StatusFailed, nil); updateErr != nil {
				log.Printf("Failed to mark transaction as failed: %v", updateErr)
			}
		}
		return err
	}

	if err := w.db.UpdateTransactionStatus(ctx, txID, models.StatusSynced, &voucherNo); err != nil {
		log.Printf("Failed to update transaction status: %v", err)
		return err
	}

	w.logSyncSuccess(ctx, txID)
	log.Printf("Transaction synced successfully: %s (Voucher: %s)", msg.ID, voucherNo)

	return nil
}

func (w *Worker) logSyncError(ctx context.Context, txID uuid.UUID, err error, retryCount int) {
	errMsg := err.Error()
	syncLog := &models.SyncLog{
		TransactionID: txID,
		Status:        "ERROR",
		ErrorMessage:  &errMsg,
		RetryCount:    retryCount,
	}

	if logErr := w.db.CreateSyncLog(ctx, syncLog); logErr != nil {
		log.Printf("Failed to create sync log: %v", logErr)
	}
}

func (w *Worker) logSyncSuccess(ctx context.Context, txID uuid.UUID) {
	syncLog := &models.SyncLog{
		TransactionID: txID,
		Status:        "SUCCESS",
		RetryCount:    0,
	}

	if err := w.db.CreateSyncLog(ctx, syncLog); err != nil {
		log.Printf("Failed to create sync log: %v", err)
	}
}

func (w *Worker) isRetryableError(err error) bool {
	errStr := err.Error()
	retryableErrors := []string{
		"timeout",
		"connection refused",
		"network",
		"temporary",
	}

	for _, retryable := range retryableErrors {
		if contains(errStr, retryable) {
			return true
		}
	}
	return false
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) &&
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
		len(s) > len(substr)*2 && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
