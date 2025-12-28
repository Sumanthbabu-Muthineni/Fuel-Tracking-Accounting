package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

var (
	db        *sql.DB
	sqsClient *sqs.Client
	queueURL  string
)

// ZohoWebhookPayload represents the incoming webhook from Zoho Forms
type ZohoWebhookPayload struct {
	TransactionType string  `json:"transaction_type"`
	Quantity        float64 `json:"quantity_liters"`
	VendorName      string  `json:"vendor_name,omitempty"`
	ProjectSite     string  `json:"project_site,omitempty"`
	DateTime        string  `json:"date_time,omitempty"`
	ZohoRecordID    string  `json:"zoho_record_id"`
}

// QueueMessage is the message sent to SQS
type QueueMessage struct {
	ID     string `json:"id"`
	ZohoID string `json:"zoho_id"`
}

// Stats represents dashboard statistics
type Stats struct {
	TotalTransactions   int     `json:"total_transactions"`
	PendingTransactions int     `json:"pending_transactions"`
	SyncedTransactions  int     `json:"synced_transactions"`
	FailedTransactions  int     `json:"failed_transactions"`
	TotalLiters         float64 `json:"total_liters"`
	SuccessRate         float64 `json:"success_rate"`
}

// Transaction represents a diesel transaction
type Transaction struct {
	ID              string    `json:"id"`
	ZohoRecordID    string    `json:"zoho_record_id"`
	TransactionType string    `json:"transaction_type"`
	QuantityLiters  float64   `json:"quantity_liters"`
	VendorName      *string   `json:"vendor_name"`
	ProjectSite     *string   `json:"project_site"`
	DateTime        time.Time `json:"date_time"`
	Status          string    `json:"status"`
	TallyVoucherNo  *string   `json:"tally_voucher_no"`
	CreatedAt       time.Time `json:"created_at"`
}

// SyncLog represents a sync log entry
type SyncLog struct {
	ID               string    `json:"id"`
	ZohoRecordID     string    `json:"zoho_record_id"`
	Status           string    `json:"status"`
	RetryCount       int       `json:"retry_count"`
	ErrorMessage     *string   `json:"error_message"`
	AttemptTimestamp time.Time `json:"attempt_timestamp"`
}

func init() {
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	queueURL = os.Getenv("SQS_QUEUE_URL")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=require",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Printf("Warning: Could not connect to database: %v", err)
	}

	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Printf("Warning: Could not load AWS config: %v", err)
	}
	sqsClient = sqs.NewFromConfig(cfg)
}

// CORS headers for all responses
func corsHeaders() map[string]string {
	return map[string]string{
		"Content-Type":                "application/json",
		"Access-Control-Allow-Origin": "*",
		"Access-Control-Allow-Headers": "Content-Type,X-Webhook-Token",
		"Access-Control-Allow-Methods": "GET,POST,OPTIONS",
	}
}

func handleRequest(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	log.Printf("Request: %s %s", request.HTTPMethod, request.Path)

	// Handle CORS preflight
	if request.HTTPMethod == "OPTIONS" {
		return events.APIGatewayProxyResponse{
			StatusCode: 200,
			Headers:    corsHeaders(),
		}, nil
	}

	// Route based on path and method
	switch {
	case request.Path == "/webhook" && request.HTTPMethod == "POST":
		return handleWebhook(ctx, request)
	case request.Path == "/stats" && request.HTTPMethod == "GET":
		return handleGetStats(ctx)
	case request.Path == "/transactions" && request.HTTPMethod == "GET":
		return handleGetTransactions(ctx, request)
	case request.Path == "/sync-logs" && request.HTTPMethod == "GET":
		return handleGetSyncLogs(ctx, request)
	default:
		return events.APIGatewayProxyResponse{
			StatusCode: 404,
			Headers:    corsHeaders(),
			Body:       `{"error": "Not found"}`,
		}, nil
	}
}

func handleWebhook(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	log.Printf("Received webhook request: %s", request.Body)

	expectedToken := os.Getenv("WEBHOOK_TOKEN")
	if expectedToken != "" {
		receivedToken := request.Headers["x-webhook-token"]
		if receivedToken == "" {
			receivedToken = request.QueryStringParameters["token"]
		}
		if receivedToken != expectedToken {
			return events.APIGatewayProxyResponse{
				StatusCode: 401,
				Headers:    corsHeaders(),
				Body:       `{"error": "Unauthorized"}`,
			}, nil
		}
	}

	var payload ZohoWebhookPayload
	if err := json.Unmarshal([]byte(request.Body), &payload); err != nil {
		log.Printf("Error parsing payload: %v", err)
		return events.APIGatewayProxyResponse{
			StatusCode: 400,
			Headers:    corsHeaders(),
			Body:       fmt.Sprintf(`{"error": "Invalid payload: %v"}`, err),
		}, nil
	}

	if payload.ZohoRecordID == "" {
		return events.APIGatewayProxyResponse{
			StatusCode: 400,
			Headers:    corsHeaders(),
			Body:       `{"error": "zoho_record_id is required"}`,
		}, nil
	}

	if payload.TransactionType != "INFLOW" && payload.TransactionType != "OUTFLOW" {
		return events.APIGatewayProxyResponse{
			StatusCode: 400,
			Headers:    corsHeaders(),
			Body:       `{"error": "transaction_type must be INFLOW or OUTFLOW"}`,
		}, nil
	}

	txID := uuid.New()

	var dateTime time.Time
	if payload.DateTime != "" {
		var err error
		dateTime, err = time.Parse("2006-01-02 15:04:05", payload.DateTime)
		if err != nil {
			dateTime, err = time.Parse("2006-01-02", payload.DateTime)
			if err != nil {
				dateTime = time.Now()
			}
		}
	} else {
		dateTime = time.Now()
	}

	query := `
		INSERT INTO transactions (id, zoho_record_id, transaction_type, quantity_liters, vendor_name, project_site, date_time, sync_status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'pending', NOW(), NOW())
		ON CONFLICT (zoho_record_id) DO UPDATE SET
			transaction_type = EXCLUDED.transaction_type,
			quantity_liters = EXCLUDED.quantity_liters,
			vendor_name = EXCLUDED.vendor_name,
			project_site = EXCLUDED.project_site,
			date_time = EXCLUDED.date_time,
			updated_at = NOW()
		RETURNING id`

	var returnedID uuid.UUID
	err := db.QueryRowContext(ctx, query,
		txID,
		payload.ZohoRecordID,
		payload.TransactionType,
		payload.Quantity,
		nullString(payload.VendorName),
		nullString(payload.ProjectSite),
		dateTime,
	).Scan(&returnedID)

	if err != nil {
		log.Printf("Error inserting transaction: %v", err)
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Headers:    corsHeaders(),
			Body:       fmt.Sprintf(`{"error": "Database error: %v"}`, err),
		}, nil
	}

	msg := QueueMessage{
		ID:     returnedID.String(),
		ZohoID: payload.ZohoRecordID,
	}
	msgBody, _ := json.Marshal(msg)

	_, err = sqsClient.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    &queueURL,
		MessageBody: aws.String(string(msgBody)),
	})
	if err != nil {
		log.Printf("Error sending to SQS: %v", err)
	}

	log.Printf("Transaction created: %s (Zoho: %s)", returnedID, payload.ZohoRecordID)

	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Headers:    corsHeaders(),
		Body: fmt.Sprintf(`{"status": "success", "transaction_id": "%s", "zoho_record_id": "%s"}`,
			returnedID, payload.ZohoRecordID),
	}, nil
}

func handleGetStats(ctx context.Context) (events.APIGatewayProxyResponse, error) {
	var stats Stats

	// Total transactions
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM transactions").Scan(&stats.TotalTransactions)
	if err != nil {
		log.Printf("Error getting total: %v", err)
	}

	// Pending
	db.QueryRowContext(ctx, "SELECT COUNT(*) FROM transactions WHERE sync_status = 'pending'").Scan(&stats.PendingTransactions)

	// Synced
	db.QueryRowContext(ctx, "SELECT COUNT(*) FROM transactions WHERE sync_status = 'synced'").Scan(&stats.SyncedTransactions)

	// Failed
	db.QueryRowContext(ctx, "SELECT COUNT(*) FROM transactions WHERE sync_status = 'failed'").Scan(&stats.FailedTransactions)

	// Total liters
	db.QueryRowContext(ctx, "SELECT COALESCE(SUM(quantity_liters), 0) FROM transactions").Scan(&stats.TotalLiters)

	// Success rate
	if stats.TotalTransactions > 0 {
		stats.SuccessRate = float64(stats.SyncedTransactions) / float64(stats.TotalTransactions) * 100
	}

	body, _ := json.Marshal(stats)
	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Headers:    corsHeaders(),
		Body:       string(body),
	}, nil
}

func handleGetTransactions(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	limit := 10
	if l := request.QueryStringParameters["limit"]; l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	query := `
		SELECT id, zoho_record_id, transaction_type, COALESCE(quantity_liters, 0),
		       vendor_name, project_site, date_time, sync_status, tally_voucher_number, created_at
		FROM transactions
		ORDER BY created_at DESC
		LIMIT $1`

	rows, err := db.QueryContext(ctx, query, limit)
	if err != nil {
		log.Printf("Error querying transactions: %v", err)
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Headers:    corsHeaders(),
			Body:       fmt.Sprintf(`{"error": "Database error: %v"}`, err),
		}, nil
	}
	defer rows.Close()

	var transactions []Transaction
	for rows.Next() {
		var t Transaction
		err := rows.Scan(&t.ID, &t.ZohoRecordID, &t.TransactionType, &t.QuantityLiters,
			&t.VendorName, &t.ProjectSite, &t.DateTime, &t.Status, &t.TallyVoucherNo, &t.CreatedAt)
		if err != nil {
			log.Printf("Error scanning row: %v", err)
			continue
		}
		transactions = append(transactions, t)
	}

	if transactions == nil {
		transactions = []Transaction{}
	}

	body, _ := json.Marshal(transactions)
	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Headers:    corsHeaders(),
		Body:       string(body),
	}, nil
}

func handleGetSyncLogs(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	limit := 10
	if l := request.QueryStringParameters["limit"]; l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	// For now, return transaction sync status as logs
	query := `
		SELECT id, zoho_record_id, sync_status, 0 as retry_count, NULL as error_message, updated_at
		FROM transactions
		ORDER BY updated_at DESC
		LIMIT $1`

	rows, err := db.QueryContext(ctx, query, limit)
	if err != nil {
		log.Printf("Error querying sync logs: %v", err)
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Headers:    corsHeaders(),
			Body:       fmt.Sprintf(`{"error": "Database error: %v"}`, err),
		}, nil
	}
	defer rows.Close()

	var logs []SyncLog
	for rows.Next() {
		var l SyncLog
		err := rows.Scan(&l.ID, &l.ZohoRecordID, &l.Status, &l.RetryCount, &l.ErrorMessage, &l.AttemptTimestamp)
		if err != nil {
			log.Printf("Error scanning row: %v", err)
			continue
		}
		logs = append(logs, l)
	}

	if logs == nil {
		logs = []SyncLog{}
	}

	body, _ := json.Marshal(logs)
	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Headers:    corsHeaders(),
		Body:       string(body),
	}, nil
}

func nullString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func main() {
	lambda.Start(handleRequest)
}
