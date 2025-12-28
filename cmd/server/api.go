package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"diesel-tally-system/pkg/db"
)

type DashboardAPI struct {
	db *db.DB
}

func NewDashboardAPI(database *db.DB) *DashboardAPI {
	return &DashboardAPI{db: database}
}

// Stats represents dashboard statistics
type Stats struct {
	TotalTransactions   int     `json:"total_transactions"`
	PendingTransactions int     `json:"pending_transactions"`
	SyncedTransactions  int     `json:"synced_transactions"`
	FailedTransactions  int     `json:"failed_transactions"`
	TotalLiters         float64 `json:"total_liters"`
	TotalInflowLiters   float64 `json:"total_inflow_liters"`
	TotalOutflowLiters  float64 `json:"total_outflow_liters"`
	SuccessRate         float64 `json:"success_rate"`
}

// TransactionResponse represents a transaction for API response
type TransactionResponse struct {
	ID              string    `json:"id"`
	ZohoRecordID    string    `json:"zoho_record_id"`
	TransactionType string    `json:"transaction_type"`
	DateTime        time.Time `json:"date_time"`
	QuantityLiters  float64   `json:"quantity_liters"`
	VendorName      *string   `json:"vendor_name"`
	VehicleNumber   *string   `json:"vehicle_number"`
	DriverName      *string   `json:"driver_name"`
	Status          string    `json:"status"`
	TallyVoucherNo  *string   `json:"tally_voucher_no"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// SyncLogResponse represents a sync log for API response
type SyncLogResponse struct {
	ID               int       `json:"id"`
	TransactionID    string    `json:"transaction_id"`
	ZohoRecordID     string    `json:"zoho_record_id"`
	Status           string    `json:"status"`
	ErrorMessage     *string   `json:"error_message"`
	RetryCount       int       `json:"retry_count"`
	AttemptTimestamp time.Time `json:"attempt_timestamp"`
}

// GetStats returns dashboard statistics
func (api *DashboardAPI) GetStats(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var stats Stats
	conn := api.db.GetConn()

	// Get total transactions
	err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM transactions").Scan(&stats.TotalTransactions)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get transactions by status
	err = conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM transactions WHERE status = 'PENDING_TALLY'").Scan(&stats.PendingTransactions)
	if err != nil {
		stats.PendingTransactions = 0
	}

	err = conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM transactions WHERE status = 'SYNCED'").Scan(&stats.SyncedTransactions)
	if err != nil {
		stats.SyncedTransactions = 0
	}

	err = conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM transactions WHERE status = 'FAILED'").Scan(&stats.FailedTransactions)
	if err != nil {
		stats.FailedTransactions = 0
	}

	// Get total liters
	err = conn.QueryRowContext(ctx, "SELECT COALESCE(SUM(quantity_liters), 0) FROM transactions").Scan(&stats.TotalLiters)
	if err != nil {
		stats.TotalLiters = 0
	}

	// Get liters by type
	err = conn.QueryRowContext(ctx, "SELECT COALESCE(SUM(quantity_liters), 0) FROM transactions WHERE transaction_type = 'INFLOW'").Scan(&stats.TotalInflowLiters)
	if err != nil {
		stats.TotalInflowLiters = 0
	}

	err = conn.QueryRowContext(ctx, "SELECT COALESCE(SUM(quantity_liters), 0) FROM transactions WHERE transaction_type = 'OUTFLOW'").Scan(&stats.TotalOutflowLiters)
	if err != nil {
		stats.TotalOutflowLiters = 0
	}

	// Calculate success rate
	if stats.TotalTransactions > 0 {
		stats.SuccessRate = (float64(stats.SyncedTransactions) / float64(stats.TotalTransactions)) * 100
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// GetTransactions returns all transactions
func (api *DashboardAPI) GetTransactions(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	conn := api.db.GetConn()
	status := r.URL.Query().Get("status")
	limit := r.URL.Query().Get("limit")
	if limit == "" {
		limit = "50"
	}

	query := `
		SELECT id, zoho_record_id, transaction_type, date_time, quantity_liters,
		       vendor_name, vehicle_number, driver_name, status, tally_voucher_no,
		       created_at, updated_at
		FROM transactions
	`

	var rows *sql.Rows
	var err error

	if status != "" {
		query += " WHERE status = $1 ORDER BY created_at DESC LIMIT " + limit
		rows, err = conn.QueryContext(ctx, query, status)
	} else {
		query += " ORDER BY created_at DESC LIMIT " + limit
		rows, err = conn.QueryContext(ctx, query)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	transactions := []TransactionResponse{}
	for rows.Next() {
		var t TransactionResponse
		err := rows.Scan(&t.ID, &t.ZohoRecordID, &t.TransactionType, &t.DateTime,
			&t.QuantityLiters, &t.VendorName, &t.VehicleNumber, &t.DriverName,
			&t.Status, &t.TallyVoucherNo, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			continue
		}
		transactions = append(transactions, t)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactions)
}

// GetSyncLogs returns sync logs with transaction details
func (api *DashboardAPI) GetSyncLogs(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	conn := api.db.GetConn()
	limit := r.URL.Query().Get("limit")
	if limit == "" {
		limit = "50"
	}

	query := `
		SELECT sl.id, sl.transaction_id, t.zoho_record_id, sl.status,
		       sl.error_message, sl.retry_count, sl.attempt_timestamp
		FROM sync_logs sl
		JOIN transactions t ON sl.transaction_id = t.id
		ORDER BY sl.attempt_timestamp DESC
		LIMIT ` + limit

	rows, err := conn.QueryContext(ctx, query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	logs := []SyncLogResponse{}
	for rows.Next() {
		var log SyncLogResponse
		err := rows.Scan(&log.ID, &log.TransactionID, &log.ZohoRecordID,
			&log.Status, &log.ErrorMessage, &log.RetryCount, &log.AttemptTimestamp)
		if err != nil {
			continue
		}
		logs = append(logs, log)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}
