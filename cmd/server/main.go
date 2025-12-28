package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"diesel-tally-system/pkg/config"
	"diesel-tally-system/pkg/db"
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

	// Initialize handlers
	handler := NewHandler(cfg, database, redisQueue)
	dashboardAPI := NewDashboardAPI(database)
	dashboardHandler, err := NewDashboardHandler()
	if err != nil {
		log.Printf("Warning: Failed to load dashboard templates: %v", err)
		log.Println("Dashboard UI will not be available")
	}

	mux := http.NewServeMux()

	// Webhook endpoints
	mux.HandleFunc("/health", handler.HealthCheck)
	mux.HandleFunc("/api/v1/webhook/diesel", handler.DieselWebhook)

	// Dashboard API endpoints
	mux.HandleFunc("/api/v1/stats", dashboardAPI.GetStats)
	mux.HandleFunc("/api/v1/transactions", dashboardAPI.GetTransactions)
	mux.HandleFunc("/api/v1/sync-logs", dashboardAPI.GetSyncLogs)

	// Dashboard UI endpoints
	if dashboardHandler != nil {
		mux.HandleFunc("/", dashboardHandler.ServeIndex)
		mux.HandleFunc("/dashboard/transactions", dashboardHandler.ServeTransactions)
		mux.HandleFunc("/dashboard/sync-logs", dashboardHandler.ServeSyncLogs)
	}

	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Server starting on port %s", cfg.ServerPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Server shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}
