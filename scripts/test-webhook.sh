#!/bin/bash

HOST=${1:-localhost:8080}
TOKEN=${2:-test_token}

echo "Testing Diesel Tracking API"
echo "Host: $HOST"
echo ""

echo "1. Health Check"
curl -s http://$HOST/health | jq .
echo ""

echo "2. Test INFLOW Transaction"
curl -s -X POST http://$HOST/api/v1/webhook/diesel \
  -H "Content-Type: application/json" \
  -H "X-Zoho-Token: $TOKEN" \
  -d '{
    "zoho_record_id": "ZOHO_INFLOW_'$(date +%s)'",
    "transaction_type": "INFLOW",
    "date_time": "'$(date -u +%Y-%m-%dT%H:%M:%SZ)'",
    "quantity_liters": 1000.00,
    "vendor_name": "Test Vendor Ltd",
    "vehicle_number": "KA01AB1234",
    "driver_name": "Test Driver"
  }' | jq .
echo ""

echo "3. Test OUTFLOW Transaction"
curl -s -X POST http://$HOST/api/v1/webhook/diesel \
  -H "Content-Type: application/json" \
  -H "X-Zoho-Token: $TOKEN" \
  -d '{
    "zoho_record_id": "ZOHO_OUTFLOW_'$(date +%s)'",
    "transaction_type": "OUTFLOW",
    "date_time": "'$(date -u +%Y-%m-%dT%H:%M:%SZ)'",
    "quantity_liters": 250.50,
    "project_site": "Site A - Foundation Work",
    "vehicle_number": "KA02CD5678",
    "driver_name": "Site Operator"
  }' | jq .
echo ""

echo "4. Test Duplicate Transaction (should return duplicate status)"
curl -s -X POST http://$HOST/api/v1/webhook/diesel \
  -H "Content-Type: application/json" \
  -H "X-Zoho-Token: $TOKEN" \
  -d '{
    "zoho_record_id": "ZOHO_DUPLICATE_TEST",
    "transaction_type": "INFLOW",
    "date_time": "'$(date -u +%Y-%m-%dT%H:%M:%SZ)'",
    "quantity_liters": 100.00,
    "vendor_name": "Test Vendor"
  }' | jq .
echo ""

sleep 1

echo "5. Sending same transaction again"
curl -s -X POST http://$HOST/api/v1/webhook/diesel \
  -H "Content-Type: application/json" \
  -H "X-Zoho-Token: $TOKEN" \
  -d '{
    "zoho_record_id": "ZOHO_DUPLICATE_TEST",
    "transaction_type": "INFLOW",
    "date_time": "'$(date -u +%Y-%m-%dT%H:%M:%SZ)'",
    "quantity_liters": 100.00,
    "vendor_name": "Test Vendor"
  }' | jq .
echo ""

echo "Done!"
