#!/bin/bash
# View Tally Voucher XML

if [ -z "$1" ]; then
    echo "Usage: ./scripts/view-voucher.sh <voucher-name>"
    echo ""
    echo "Available vouchers:"
    docker exec diesel-worker ls -1 /vouchers/ 2>/dev/null | sed 's/.xml$//'
    exit 1
fi

VOUCHER_FILE="$1"
if [[ ! "$VOUCHER_FILE" == *.xml ]]; then
    VOUCHER_FILE="${VOUCHER_FILE}.xml"
fi

echo "==================================="
echo "Tally Voucher: $VOUCHER_FILE"
echo "==================================="
echo ""

docker exec diesel-worker cat "/vouchers/$VOUCHER_FILE" 2>/dev/null || echo "Voucher not found: $VOUCHER_FILE"
