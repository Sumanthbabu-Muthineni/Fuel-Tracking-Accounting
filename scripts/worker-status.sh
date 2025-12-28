#!/bin/bash
# Worker Status and Mock Voucher Viewer

echo "==================================="
echo "Worker Status"
echo "==================================="
echo ""

# Check if worker is running
if docker ps | grep -q diesel-worker; then
    echo "✅ Worker Status: RUNNING"
    echo ""

    # Show recent logs
    echo "Recent Worker Logs (last 10 lines):"
    echo "-----------------------------------"
    docker logs diesel-worker --tail 10
    echo ""

    # Show generated mock vouchers
    echo "==================================="
    echo "Generated Mock Vouchers"
    echo "==================================="
    echo ""
    docker exec diesel-worker ls -lh /vouchers/ 2>/dev/null || echo "No vouchers generated yet"
    echo ""

    # Show queue length
    echo "==================================="
    echo "Redis Queue Status"
    echo "==================================="
    docker exec diesel-redis redis-cli LLEN diesel_tracking_queue
    echo "pending transactions in queue"
    echo ""
else
    echo "❌ Worker Status: NOT RUNNING"
    echo ""
    echo "Start worker with: docker compose up -d worker"
fi
