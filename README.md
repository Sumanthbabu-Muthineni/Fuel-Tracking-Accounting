# Diesel Tracking & Tally Automation System

A full-stack enterprise automation system that integrates **Zoho Forms** with **Tally Prime** accounting software. Built with Go, featuring dual deployment architectures: traditional EC2-based and serverless AWS managed services.

## Overview

This system automates the tracking of diesel transactions (purchases and consumption) from field data entry to accounting ledger entries, eliminating manual data entry and reducing errors.

### Key Features

- **Real-time Webhook Integration** - Receives transaction data from Zoho Forms instantly
- **Dual Architecture Support** - EC2-based (development) and AWS Serverless (production)
- **Tally Prime XML API Integration** - Creates Journal vouchers automatically
- **Admin Dashboard** - Real-time monitoring with auto-refresh
- **Queue-based Processing** - Reliable message handling with retry logic
- **Database Persistence** - Full transaction history with sync status tracking

## System Architecture

### Development Architecture (EC2-based)

```
┌─────────────┐     ┌─────────────────────────────────────────────┐
│  Zoho Form  │────▶│           Linux EC2 Server                  │
│  (Webhook)  │     │  ┌─────────┐  ┌──────────┐  ┌─────────┐   │
└─────────────┘     │  │ Go HTTP │  │PostgreSQL│  │  Redis  │   │
                    │  │ Server  │  │    DB    │  │  Queue  │   │
                    │  └────┬────┘  └──────────┘  └────┬────┘   │
                    └───────┼──────────────────────────┼────────┘
                            │                          │
                            ▼                          ▼
                    ┌──────────────┐          ┌──────────────┐
                    │   Admin      │          │ Windows EC2  │
                    │  Dashboard   │          │ Worker.exe + │
                    │              │          │ Tally Prime  │
                    └──────────────┘          └──────────────┘
```

### Production Architecture (AWS Managed Services)

```
┌─────────────┐     ┌───────────────┐     ┌─────────────────────┐
│  Zoho Form  │────▶│  API Gateway  │────▶│  Lambda Function    │
│  (Webhook)  │     │  (REST API)   │     │  (Go Runtime)       │
└─────────────┘     └───────────────┘     └──────────┬──────────┘
                                                     │
                                          ┌──────────┴──────────┐
                                          ▼                     ▼
                                   ┌─────────────┐      ┌──────────────┐
                                   │    RDS      │      │  SQS Queue   │
                                   │  PostgreSQL │      │              │
                                   └─────────────┘      └──────┬───────┘
                                          ▲                    │
                    ┌──────────────┐      │                    ▼
                    │   EC2 UI     │──────┘           ┌────────────────┐
                    │  Dashboard   │                  │  Windows EC2   │
                    └──────────────┘                  │  Worker + Tally│
                                                      └────────────────┘
```

## Technology Stack

| Layer | Technology |
|-------|------------|
| **Language** | Go 1.21 |
| **Database** | PostgreSQL 15 |
| **Queue** | Redis (Dev) / AWS SQS (Prod) |
| **Web Framework** | net/http (stdlib) |
| **Cloud** | AWS (EC2, RDS, Lambda, API Gateway, SQS) |
| **Accounting** | Tally Prime (XML HTTP API) |
| **Form Builder** | Zoho Forms (Webhook) |

## Project Structure

```
diesel-tally-system/
├── cmd/
│   ├── server/              # HTTP server - webhook handler, API, dashboard
│   │   ├── main.go          # Server entry point
│   │   ├── handlers.go      # Webhook and API handlers
│   │   └── dashboard.go     # Dashboard API endpoints
│   └── worker/              # Background worker - Tally sync
│       └── main.go          # Worker entry point
├── pkg/
│   ├── config/              # Configuration management
│   ├── db/                  # PostgreSQL database layer
│   ├── models/              # Data models and types
│   ├── queue/               # Redis queue implementation
│   └── tally/               # Tally Prime XML API client
│       ├── client.go        # HTTP client for Tally
│       └── xml.go           # XML voucher generation
├── lambda/                  # AWS Lambda function (production)
│   └── main.go              # Lambda handler with API Gateway integration
├── migrations/              # Database schema migrations
├── templates/               # HTML templates for dashboard
├── production-ui/           # Static UI for production dashboard
├── scripts/                 # Utility scripts
├── Dockerfile               # Container build for server
├── Dockerfile.worker        # Container build for worker
├── docker-compose.yml       # Local development setup
└── Makefile                 # Build automation
```

## Core Components

### 1. Webhook Server (`cmd/server/`)

Receives POST requests from Zoho Forms containing diesel transaction data:
- Validates incoming payload
- Stores transaction in PostgreSQL
- Queues transaction for Tally sync
- Serves admin dashboard

### 2. Worker (`cmd/worker/`)

Background process that:
- Polls Redis/SQS queue for pending transactions
- Generates Tally XML vouchers
- Sends vouchers to Tally Prime via XML HTTP API
- Updates transaction status in database

### 3. Tally Integration (`pkg/tally/`)

Handles communication with Tally Prime:
- XML envelope generation for Journal vouchers
- HTTP POST to Tally's XML API
- Response parsing and error handling

### 4. Lambda Function (`lambda/`)

Serverless webhook handler for production:
- API Gateway integration
- RDS PostgreSQL connection
- SQS message publishing
- Dashboard API endpoints

## Database Schema

```sql
CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    zoho_record_id VARCHAR(100) NOT NULL UNIQUE,
    transaction_type VARCHAR(10) NOT NULL CHECK (transaction_type IN ('INFLOW', 'OUTFLOW')),
    date_time TIMESTAMP NOT NULL,
    vehicle_number VARCHAR(20),
    driver_name VARCHAR(100),
    quantity_liters NUMERIC(10,2) NOT NULL,
    vendor_name VARCHAR(100),
    project_site VARCHAR(100),
    raw_payload JSONB,
    status VARCHAR(20) DEFAULT 'PENDING_TALLY' CHECK (status IN ('PENDING_TALLY', 'SYNCED', 'FAILED')),
    tally_voucher_no VARCHAR(50),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE sync_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID REFERENCES transactions(id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL,
    error_message TEXT,
    attempt_timestamp TIMESTAMP DEFAULT NOW()
);
```

## Building & Running

### Prerequisites

- Go 1.21+
- PostgreSQL 14+
- Redis 7+ (for development)
- Docker & Docker Compose (optional)

### Local Development

```bash
# Clone and setup
git clone <repository>
cd diesel-tally-system

# Copy environment template
cp .env.example .env
# Edit .env with your configuration

# Run with Docker Compose
docker compose up -d

# Or run directly
go run ./cmd/server
```

### Build Executables

```bash
# Build server (Linux)
go build -o server ./cmd/server

# Build worker (Windows - for Tally machine)
GOOS=windows GOARCH=amd64 go build -o worker.exe ./cmd/worker

# Build Lambda function
cd lambda
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bootstrap main.go
zip lambda.zip bootstrap
```

## API Endpoints

### Webhook Endpoint

```http
POST /api/v1/webhook/diesel
Content-Type: application/json

{
    "zoho_record_id": "12345678901234",
    "transaction_type": "INFLOW",
    "date_time": "25-Dec-2025 12:00 PM",
    "quantity_liters": 100.50,
    "vendor_name": "Diesel Supplier Co",
    "vehicle_number": "AP-16-TK-1234"
}
```

### Dashboard API

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/stats` | GET | Transaction statistics |
| `/api/v1/transactions` | GET | List transactions |
| `/api/v1/sync-logs` | GET | Sync log history |
| `/health` | GET | Health check |

## Tally XML Integration

The system generates Tally-compatible XML for Journal vouchers:

```xml
<ENVELOPE>
  <HEADER>
    <VERSION>1</VERSION>
    <TALLYREQUEST>Import</TALLYREQUEST>
    <TYPE>Data</TYPE>
    <ID>Vouchers</ID>
  </HEADER>
  <BODY>
    <DESC>
      <STATICVARIABLES>
        <SVCURRENTCOMPANY>Company Name</SVCURRENTCOMPANY>
      </STATICVARIABLES>
    </DESC>
    <DATA>
      <TALLYMESSAGE>
        <VOUCHER DATE="20250402" VCHTYPE="Journal" ACTION="Create">
          <DATE>20250402</DATE>
          <NARRATION>Diesel Purchase - Zoho: 12345</NARRATION>
          <VOUCHERTYPENAME>Journal</VOUCHERTYPENAME>
          <ALLLEDGERENTRIES.LIST>
            <LEDGERNAME>Vendor Name</LEDGERNAME>
            <ISDEEMEDPOSITIVE>No</ISDEEMEDPOSITIVE>
            <AMOUNT>10050.00</AMOUNT>
          </ALLLEDGERENTRIES.LIST>
          <ALLLEDGERENTRIES.LIST>
            <LEDGERNAME>Diesel Stock</LEDGERNAME>
            <ISDEEMEDPOSITIVE>Yes</ISDEEMEDPOSITIVE>
            <AMOUNT>-10050.00</AMOUNT>
          </ALLLEDGERENTRIES.LIST>
        </VOUCHER>
      </TALLYMESSAGE>
    </DATA>
  </BODY>
</ENVELOPE>
```

## AWS Production Deployment

### Resources Created

| Service | Resource | Purpose |
|---------|----------|---------|
| **RDS** | diesel-tracking-db | PostgreSQL database |
| **SQS** | diesel-sync-queue | Message queue |
| **SQS** | diesel-sync-dlq | Dead letter queue |
| **Lambda** | diesel-webhook-handler | Webhook + API handler |
| **API Gateway** | diesel-webhook-api | REST API endpoint |
| **EC2** | diesel-dashboard-prod | UI hosting |

### Lambda Deployment

```bash
cd lambda

# Build
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bootstrap main.go
zip lambda.zip bootstrap

# Deploy
aws lambda update-function-code \
    --function-name diesel-webhook-handler \
    --zip-file fileb://lambda.zip
```

## Environment Variables

| Variable | Description |
|----------|-------------|
| `SERVER_PORT` | HTTP server port (default: 8080) |
| `POSTGRES_HOST` | PostgreSQL host |
| `POSTGRES_PORT` | PostgreSQL port |
| `POSTGRES_USER` | Database username |
| `POSTGRES_PASSWORD` | Database password |
| `POSTGRES_DB` | Database name |
| `REDIS_HOST` | Redis host (dev only) |
| `REDIS_PORT` | Redis port (dev only) |
| `TALLY_HOST` | Tally server address |
| `TALLY_PORT` | Tally HTTP port |
| `TALLY_COMPANY` | Tally company name |
| `ZOHO_WEBHOOK_TOKEN` | Webhook authentication token |

## Security Considerations

- Webhook token validation for Zoho requests
- Database credentials via environment variables
- AWS IAM roles for Lambda permissions
- Security groups restricting database access
- HTTPS enforcement in production (via API Gateway)

## Monitoring & Troubleshooting

### Check Transaction Status

```bash
# View recent transactions
SELECT zoho_record_id, status, created_at
FROM transactions
ORDER BY created_at DESC LIMIT 10;

# Check failed transactions
SELECT * FROM transactions WHERE status = 'FAILED';

# View sync attempts
SELECT * FROM sync_logs ORDER BY attempt_timestamp DESC;
```

### View Logs

```bash
# Server logs (EC2)
tail -f server.log

# Lambda logs (AWS)
aws logs tail /aws/lambda/diesel-webhook-handler --follow

# Worker logs (Windows)
# Check PowerShell console output
```

## Development vs Production Comparison

| Aspect | Development (EC2) | Production (AWS) |
|--------|-------------------|------------------|
| Webhook | HTTP Server | API Gateway |
| Queue | Redis | SQS |
| Database | Local PostgreSQL | RDS PostgreSQL |
| Compute | EC2 Instance | Lambda |
| Dashboard | Server-rendered | Static + API |
| Scaling | Manual | Auto-scaling |
| Cost Model | Fixed | Pay-per-request |

## License

Private - Internal Use Only


