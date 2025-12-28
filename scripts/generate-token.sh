#!/bin/bash

echo "Generating Secure Webhook Token..."
echo ""
TOKEN=$(openssl rand -hex 32)
echo "Your secure token:"
echo ""
echo "============================================"
echo "$TOKEN"
echo "============================================"
echo ""
echo "Add this to your .env file:"
echo "ZOHO_WEBHOOK_TOKEN=$TOKEN"
echo ""
echo "Add this to Zoho Forms webhook header:"
echo "Header Name: X-Zoho-Token"
echo "Header Value: $TOKEN"
echo ""
