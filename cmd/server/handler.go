package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"diesel-tally-system/pkg/config"
	"diesel-tally-system/pkg/db"
	"diesel-tally-system/pkg/models"
	"diesel-tally-system/pkg/queue"

	"github.com/google/uuid"
)

type Handler struct {
	cfg   *config.Config
	db    *db.DB
	queue *queue.RedisQueue
}

func NewHandler(cfg *config.Config, database *db.DB, redisQueue *queue.RedisQueue) *Handler {
	return &Handler{
		cfg:   cfg,
		db:    database,
		queue: redisQueue,
	}
}

type WebhookPayload struct {
	ZohoRecordID   string                 `json:"zoho_record_id"`
	TransactionType string                 `json:"transaction_type"`
	DateTime       string                 `json:"date_time"`
	VehicleNumber  string                 `json:"vehicle_number,omitempty"`
	DriverName     string                 `json:"driver_name,omitempty"`
	QuantityLiters float64                `json:"quantity_liters"`
	VendorName     string                 `json:"vendor_name,omitempty"`
	ProjectSite    string                 `json:"project_site,omitempty"`
	RawData        map[string]interface{} `json:"raw_data,omitempty"`
}

func normalizeZohoPayload(raw map[string]interface{}) WebhookPayload {
	payload := WebhookPayload{
		RawData: raw,
	}

	// Map Zoho field labels to our expected field names
	fieldMappings := map[string]string{
		"Record ID":              "zoho_record_id",
		"record_id":              "zoho_record_id",
		"zoho_record_id":         "zoho_record_id",
		"Transaction Type":       "transaction_type",
		"transaction_type":       "transaction_type",
		"Date & Time":            "date_time",
		"Date and Time":          "date_time",
		"date_time":              "date_time",
		"Quantity in liters":     "quantity_liters",
		"Quantity (Liters)":      "quantity_liters",
		"quantity_liters":        "quantity_liters",
		"Vendor Name":            "vendor_name",
		"vendor_name":            "vendor_name",
		"Vehicle Number":         "vehicle_number",
		"vehicle_number":         "vehicle_number",
		"Driver Name":            "driver_name",
		"driver_name":            "driver_name",
		"Note or remarks about the transaction":  "remarks",
		"Notes or remarks about the transaction": "remarks",
		"remarks":                                "remarks",
		"Contact number of driver":               "contact_number",
		"contact_number":                         "contact_number",
		"Project Site":                           "project_site",
		"project_site":                           "project_site",
	}

	normalizedData := make(map[string]interface{})
	for key, value := range raw {
		if mappedKey, exists := fieldMappings[key]; exists {
			normalizedData[mappedKey] = value
		}
	}

	if val, ok := normalizedData["zoho_record_id"].(string); ok {
		payload.ZohoRecordID = val
	}
	if val, ok := normalizedData["transaction_type"].(string); ok {
		payload.TransactionType = strings.ToUpper(val)
	}
	if val, ok := normalizedData["date_time"].(string); ok {
		payload.DateTime = val
	}
	if val, ok := normalizedData["quantity_liters"].(float64); ok {
		payload.QuantityLiters = val
	} else if val, ok := normalizedData["quantity_liters"].(string); ok {
		if parsed, err := strconv.ParseFloat(val, 64); err == nil {
			payload.QuantityLiters = parsed
		}
	}
	if val, ok := normalizedData["vendor_name"].(string); ok {
		payload.VendorName = val
	}
	if val, ok := normalizedData["vehicle_number"].(string); ok {
		payload.VehicleNumber = val
	}
	if val, ok := normalizedData["driver_name"].(string); ok {
		payload.DriverName = val
	}
	if val, ok := normalizedData["project_site"].(string); ok {
		payload.ProjectSite = val
	}

	return payload
}

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	status := map[string]string{
		"status": "ok",
	}

	if err := h.db.Ping(ctx); err != nil {
		status["database"] = "error"
		status["status"] = "degraded"
	} else {
		status["database"] = "ok"
	}

	if err := h.queue.Ping(ctx); err != nil {
		status["redis"] = "error"
		status["status"] = "degraded"
	} else {
		status["redis"] = "ok"
	}

	w.Header().Set("Content-Type", "application/json")
	if status["status"] == "degraded" {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	json.NewEncoder(w).Encode(status)
}

func (h *Handler) DieselWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if h.cfg.ZohoWebhookToken != "" {
		token := r.Header.Get("X-Zoho-Token")
		if token != h.cfg.ZohoWebhookToken {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
	}

	var rawPayload map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&rawPayload); err != nil {
		log.Printf("Failed to decode webhook payload: %v", err)
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	payload := normalizeZohoPayload(rawPayload)

	if err := h.validatePayload(&payload); err != nil {
		log.Printf("Invalid webhook payload: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	tx, err := h.buildTransaction(&payload)
	if err != nil {
		log.Printf("Failed to build transaction: %v", err)
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}

	if err := h.db.CreateTransaction(ctx, tx); err != nil {
		if strings.Contains(err.Error(), "duplicate") {
			log.Printf("Duplicate zoho_record_id received: %s", payload.ZohoRecordID)
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"status": "duplicate", "message": "Already processed"})
			return
		}
		log.Printf("Failed to create transaction: %v", err)
		http.Error(w, "Failed to save transaction", http.StatusInternalServerError)
		return
	}

	queueMsg := &models.QueueMessage{
		ID:     tx.ID.String(),
		ZohoID: tx.ZohoRecordID,
		Type:   tx.TransactionType,
		Liters: tx.QuantityLiters,
		Date:   tx.DateTime.Format(time.RFC3339),
	}

	if err := h.queue.Enqueue(ctx, queueMsg); err != nil {
		log.Printf("Failed to enqueue message: %v", err)
	}

	log.Printf("Transaction created: %s (Zoho: %s)", tx.ID, tx.ZohoRecordID)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":         "success",
		"transaction_id": tx.ID.String(),
	})
}

func (h *Handler) validatePayload(p *WebhookPayload) error {
	if p.ZohoRecordID == "" {
		return fmt.Errorf("zoho_record_id is required")
	}
	if p.TransactionType == "" {
		return fmt.Errorf("transaction_type is required")
	}
	if p.TransactionType != "INFLOW" && p.TransactionType != "OUTFLOW" {
		return fmt.Errorf("transaction_type must be INFLOW or OUTFLOW")
	}
	if p.QuantityLiters <= 0 {
		return fmt.Errorf("quantity_liters must be positive")
	}
	if p.DateTime == "" {
		return fmt.Errorf("date_time is required")
	}
	return nil
}

func (h *Handler) buildTransaction(p *WebhookPayload) (*models.Transaction, error) {
	dateFormats := []string{
		time.RFC3339,                // 2006-01-02T15:04:05Z07:00
		"2006-01-02T15:04:05",       // 2006-01-02T15:04:05
		"02-Jan-2006 03:04 PM",      // 23-Dec-2025 12:15 PM (Zoho format)
		"02-Jan-2006 15:04:05",      // 23-Dec-2025 12:15:30
		"2006-01-02 15:04:05",       // 2006-01-02 12:15:30
	}

	var dateTime time.Time
	var err error
	for _, format := range dateFormats {
		dateTime, err = time.Parse(format, p.DateTime)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("invalid date_time format '%s': tried %d formats", p.DateTime, len(dateFormats))
	}

	tx := &models.Transaction{
		ID:             uuid.New(),
		ZohoRecordID:   p.ZohoRecordID,
		TransactionType: models.TransactionType(p.TransactionType),
		DateTime:       dateTime,
		QuantityLiters: p.QuantityLiters,
		Status:         models.StatusPendingTally,
		RawPayload:     p.RawData,
	}

	if p.VehicleNumber != "" {
		tx.VehicleNumber = &p.VehicleNumber
	}
	if p.DriverName != "" {
		tx.DriverName = &p.DriverName
	}
	if p.VendorName != "" {
		tx.VendorName = &p.VendorName
	}
	if p.ProjectSite != "" {
		tx.ProjectSite = &p.ProjectSite
	}

	return tx, nil
}
