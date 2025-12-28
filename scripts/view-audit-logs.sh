#!/bin/bash
# View Application Audit Logs (sync_logs table)

echo "=========================================="
echo "APPLICATION AUDIT LOGS (Sync Logs)"
echo "=========================================="
echo ""

# Check if limit parameter is provided
LIMIT=${1:-10}

echo "Showing last $LIMIT sync attempts..."
echo ""

docker exec diesel-postgres psql -U postgres -d diesel_tracking << 'EOF'
SELECT
    sl.id,
    t.zoho_record_id,
    t.transaction_type,
    t.quantity_liters,
    sl.status,
    sl.retry_count,
    COALESCE(sl.error_message, 'N/A') as error,
    t.tally_voucher_no,
    sl.attempt_timestamp
FROM sync_logs sl
JOIN transactions t ON sl.transaction_id = t.id
ORDER BY sl.attempt_timestamp DESC
LIMIT 10;
EOF

echo ""
echo "=========================================="
echo "SUMMARY STATISTICS"
echo "=========================================="
echo ""

docker exec diesel-postgres psql -U postgres -d diesel_tracking << 'EOF'
-- Total sync attempts
SELECT 'Total Sync Attempts' as metric, COUNT(*) as count FROM sync_logs;

-- Success vs Error
SELECT 'By Status' as category, status, COUNT(*) as count
FROM sync_logs
GROUP BY status;

-- Transactions with retries
SELECT 'Transactions with Retries' as metric, COUNT(DISTINCT transaction_id) as count
FROM sync_logs
WHERE retry_count > 0;
EOF

echo ""
echo "=========================================="
echo "To view more logs, run: ./scripts/view-audit-logs.sh <number>"
echo "Example: ./scripts/view-audit-logs.sh 50"
echo "=========================================="
