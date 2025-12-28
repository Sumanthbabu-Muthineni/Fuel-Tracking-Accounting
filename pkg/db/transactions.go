package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"diesel-tally-system/pkg/models"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

func (db *DB) CreateTransaction(ctx context.Context, tx *models.Transaction) error {
	rawPayloadJSON, err := json.Marshal(tx.RawPayload)
	if err != nil {
		return fmt.Errorf("failed to marshal raw payload: %w", err)
	}

	query := `
		INSERT INTO transactions (
			id, zoho_record_id, transaction_type, date_time,
			vehicle_number, driver_name, quantity_liters,
			vendor_name, project_site, raw_payload, status
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING created_at, updated_at
	`

	err = db.conn.QueryRowContext(
		ctx, query,
		tx.ID, tx.ZohoRecordID, tx.TransactionType, tx.DateTime,
		tx.VehicleNumber, tx.DriverName, tx.QuantityLiters,
		tx.VendorName, tx.ProjectSite, rawPayloadJSON, tx.Status,
	).Scan(&tx.CreatedAt, &tx.UpdatedAt)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return fmt.Errorf("duplicate zoho_record_id: %w", err)
		}
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}

func (db *DB) GetTransactionByID(ctx context.Context, id uuid.UUID) (*models.Transaction, error) {
	query := `
		SELECT id, zoho_record_id, transaction_type, date_time,
			vehicle_number, driver_name, quantity_liters,
			vendor_name, project_site, raw_payload, status,
			tally_voucher_no, created_at, updated_at
		FROM transactions
		WHERE id = $1
	`

	tx := &models.Transaction{}
	var rawPayloadJSON []byte

	err := db.conn.QueryRowContext(ctx, query, id).Scan(
		&tx.ID, &tx.ZohoRecordID, &tx.TransactionType, &tx.DateTime,
		&tx.VehicleNumber, &tx.DriverName, &tx.QuantityLiters,
		&tx.VendorName, &tx.ProjectSite, &rawPayloadJSON, &tx.Status,
		&tx.TallyVoucherNo, &tx.CreatedAt, &tx.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("transaction not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	if err := json.Unmarshal(rawPayloadJSON, &tx.RawPayload); err != nil {
		return nil, fmt.Errorf("failed to unmarshal raw payload: %w", err)
	}

	return tx, nil
}

func (db *DB) UpdateTransactionStatus(ctx context.Context, id uuid.UUID, status models.TransactionStatus, voucherNo *string) error {
	query := `
		UPDATE transactions
		SET status = $1, tally_voucher_no = $2, updated_at = NOW()
		WHERE id = $3
	`

	result, err := db.conn.ExecContext(ctx, query, status, voucherNo, id)
	if err != nil {
		return fmt.Errorf("failed to update transaction status: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("transaction not found")
	}

	return nil
}

func (db *DB) GetPendingTransactions(ctx context.Context, limit int) ([]*models.Transaction, error) {
	query := `
		SELECT id, zoho_record_id, transaction_type, date_time,
			vehicle_number, driver_name, quantity_liters,
			vendor_name, project_site, raw_payload, status,
			tally_voucher_no, created_at, updated_at
		FROM transactions
		WHERE status = $1
		ORDER BY created_at ASC
		LIMIT $2
	`

	rows, err := db.conn.QueryContext(ctx, query, models.StatusPendingTally, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query pending transactions: %w", err)
	}
	defer rows.Close()

	var transactions []*models.Transaction

	for rows.Next() {
		tx := &models.Transaction{}
		var rawPayloadJSON []byte

		err := rows.Scan(
			&tx.ID, &tx.ZohoRecordID, &tx.TransactionType, &tx.DateTime,
			&tx.VehicleNumber, &tx.DriverName, &tx.QuantityLiters,
			&tx.VendorName, &tx.ProjectSite, &rawPayloadJSON, &tx.Status,
			&tx.TallyVoucherNo, &tx.CreatedAt, &tx.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}

		if err := json.Unmarshal(rawPayloadJSON, &tx.RawPayload); err != nil {
			return nil, fmt.Errorf("failed to unmarshal raw payload: %w", err)
		}

		transactions = append(transactions, tx)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return transactions, nil
}

func (db *DB) CreateSyncLog(ctx context.Context, log *models.SyncLog) error {
	query := `
		INSERT INTO sync_logs (transaction_id, status, error_message, retry_count)
		VALUES ($1, $2, $3, $4)
		RETURNING id, attempt_timestamp
	`

	err := db.conn.QueryRowContext(
		ctx, query,
		log.TransactionID, log.Status, log.ErrorMessage, log.RetryCount,
	).Scan(&log.ID, &log.AttemptTimestamp)

	if err != nil {
		return fmt.Errorf("failed to create sync log: %w", err)
	}

	return nil
}
