-- Diesel Tracking System Schema

-- Transactions Table
CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    zoho_record_id VARCHAR(100) UNIQUE NOT NULL,
    transaction_type VARCHAR(10) CHECK (transaction_type IN ('INFLOW', 'OUTFLOW')) NOT NULL,

    date_time TIMESTAMP NOT NULL,
    vehicle_number VARCHAR(20),
    driver_name VARCHAR(100),
    quantity_liters DECIMAL(10, 2) NOT NULL,
    vendor_name VARCHAR(100),
    project_site VARCHAR(100),

    raw_payload JSONB,
    status VARCHAR(20) DEFAULT 'PENDING_TALLY' CHECK (status IN ('PENDING_TALLY', 'SYNCED', 'FAILED')),
    tally_voucher_no VARCHAR(50),

    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Sync Logs Table
CREATE TABLE IF NOT EXISTS sync_logs (
    id SERIAL PRIMARY KEY,
    transaction_id UUID REFERENCES transactions(id) ON DELETE CASCADE,
    attempt_timestamp TIMESTAMP DEFAULT NOW(),
    status VARCHAR(20) NOT NULL,
    error_message TEXT,
    retry_count INT DEFAULT 0
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_transactions_status ON transactions(status);
CREATE INDEX IF NOT EXISTS idx_transactions_created_at ON transactions(created_at);
CREATE INDEX IF NOT EXISTS idx_sync_logs_transaction_id ON sync_logs(transaction_id);
CREATE INDEX IF NOT EXISTS idx_sync_logs_attempt_timestamp ON sync_logs(attempt_timestamp);

-- Updated timestamp trigger
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_transactions_updated_at BEFORE UPDATE
    ON transactions FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
