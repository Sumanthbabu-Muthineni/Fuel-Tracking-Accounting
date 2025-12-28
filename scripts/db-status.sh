#!/bin/bash

CONTAINER=${1:-diesel-postgres}
DB=${2:-diesel_tracking}

echo "Diesel Tracking Database Status"
echo "================================"
echo ""

echo "Total Transactions:"
docker exec $CONTAINER psql -U postgres -d $DB -t -c "SELECT COUNT(*) FROM transactions;"
echo ""

echo "Transactions by Status:"
docker exec $CONTAINER psql -U postgres -d $DB -c "
SELECT status, COUNT(*) as count
FROM transactions
GROUP BY status
ORDER BY status;
"
echo ""

echo "Transactions by Type:"
docker exec $CONTAINER psql -U postgres -d $DB -c "
SELECT transaction_type, COUNT(*) as count, SUM(quantity_liters) as total_liters
FROM transactions
GROUP BY transaction_type;
"
echo ""

echo "Recent Transactions (Last 10):"
docker exec $CONTAINER psql -U postgres -d $DB -c "
SELECT
    LEFT(id::text, 8) as id,
    zoho_record_id,
    transaction_type,
    quantity_liters,
    status,
    created_at
FROM transactions
ORDER BY created_at DESC
LIMIT 10;
"
echo ""

echo "Sync Logs Summary:"
docker exec $CONTAINER psql -U postgres -d $DB -c "
SELECT status, COUNT(*) as count
FROM sync_logs
GROUP BY status;
"
