package models

import (
	"time"

	"github.com/google/uuid"
)

type TransactionType string

const (
	TransactionTypeInflow  TransactionType = "INFLOW"
	TransactionTypeOutflow TransactionType = "OUTFLOW"
)

type TransactionStatus string

const (
	StatusPendingTally TransactionStatus = "PENDING_TALLY"
	StatusSynced       TransactionStatus = "SYNCED"
	StatusFailed       TransactionStatus = "FAILED"
)

type Transaction struct {
	ID             uuid.UUID         `json:"id" db:"id"`
	ZohoRecordID   string            `json:"zoho_record_id" db:"zoho_record_id"`
	TransactionType TransactionType   `json:"transaction_type" db:"transaction_type"`
	DateTime       time.Time         `json:"date_time" db:"date_time"`
	VehicleNumber  *string           `json:"vehicle_number,omitempty" db:"vehicle_number"`
	DriverName     *string           `json:"driver_name,omitempty" db:"driver_name"`
	QuantityLiters float64           `json:"quantity_liters" db:"quantity_liters"`
	VendorName     *string           `json:"vendor_name,omitempty" db:"vendor_name"`
	ProjectSite    *string           `json:"project_site,omitempty" db:"project_site"`
	RawPayload     map[string]interface{} `json:"raw_payload,omitempty" db:"raw_payload"`
	Status         TransactionStatus `json:"status" db:"status"`
	TallyVoucherNo *string           `json:"tally_voucher_no,omitempty" db:"tally_voucher_no"`
	CreatedAt      time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at" db:"updated_at"`
}

type SyncLog struct {
	ID               int       `json:"id" db:"id"`
	TransactionID    uuid.UUID `json:"transaction_id" db:"transaction_id"`
	AttemptTimestamp time.Time `json:"attempt_timestamp" db:"attempt_timestamp"`
	Status           string    `json:"status" db:"status"`
	ErrorMessage     *string   `json:"error_message,omitempty" db:"error_message"`
	RetryCount       int       `json:"retry_count" db:"retry_count"`
}

type QueueMessage struct {
	ID       string          `json:"id"`
	ZohoID   string          `json:"zoho_id"`
	Type     TransactionType `json:"type"`
	Liters   float64         `json:"liters"`
	Date     string          `json:"date"`
}
