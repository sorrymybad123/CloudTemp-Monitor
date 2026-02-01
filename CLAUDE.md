# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

CloudTemp Monitor is a cloud-native temperature monitoring system MVP with a React + TypeScript frontend and Go + Gin backend. It uses AWS IoT Core, Lambda, and S3 for data collection and storage.

## Architecture

```
[Simulator/Device] → MQTT → AWS IoT Core (Thing Shadow + Rule) → Lambda → S3
                                                                   ↓
[Go Backend API] ← IoT Shadow/S3 ←──────────────────────────────────┘
        ↓
[React Frontend]
```

## Key Design Decisions

### Data Storage Strategy
- **Current State**: Stored in AWS IoT Thing Shadow (single source of truth, auto-versioned)
- **History/Alerts**: Stored in S3 with time-partitioned keys (`history/YYYY/MM/DD/HH/` and `alerts/YYYY/MM/DD/`)
- **Rationale**: Thing Shadow eliminates need for a "latest" table or database; S3 is sufficient for MVP, can migrate to DynamoDB/Timestream later

### Mock vs Real Data
- Backend uses **mock data** by default for local development (`services/mock.go`)
- To use real AWS: Initialize IoT and S3 clients in `handlers/*.go` and uncomment real service calls
- Toggle via handler implementation - currently all handlers use mock service

### State Management
- Frontend uses **Zustand** (not Redux) for lightweight, simple state management
- Auto-refreshes every 10 seconds for current temperature, history, and alerts

## Common Development Tasks

### Running the Backend

```bash
cd backend
go mod download
go run main.go
```

Backend runs on `http://localhost:8080`

### Running the Frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend runs on `http://localhost:5173` with Vite dev proxy to backend at `/api`

### Building for Production

**Backend:**
```bash
cd backend
CGO_ENABLED=0 GOOS=linux go build -o main .
```

**Frontend:**
```bash
cd frontend
npm run build
```

### Docker Development

```bash
docker-compose up --build
```

### Testing API Endpoints

```bash
# Current temperature
curl http://localhost:8080/api/temperature/current

# History (default 360 readings, max 1000)
curl http://localhost:8080/api/temperature/history?limit=100

# Alerts
curl http://localhost:8080/api/alerts?limit=10
```

## Directory Structure

```
backend/
├── main.go              # Entry point, CORS config, routing
├── handlers/            # HTTP request handlers
│   ├── temperature.go   # /api/temperature/* endpoints
│   └── alert.go         # /api/alerts endpoint
├── services/            # Business logic
│   ├── iot.go          # AWS IoT Thing Shadow operations
│   ├── s3.go           # S3 read/write operations
│   └── mock.go         # Mock data for local dev
└── models/              # Data structures
    ├── temperature.go  # Temperature models
    └── alert.go        # Alert models

frontend/
└── src/
    ├── components/     # React components
    │   ├── Dashboard.tsx
    │   ├── CurrentTemperature.tsx
    │   ├── TemperatureChart.tsx
    │   └── AlertList.tsx
    ├── services/       # API service layer (axios)
    │   ├── temperatureService.ts
    │   └── alertService.ts
    └── hooks/          # Zustand store
        └── useTemperatureStore.ts

lambda/aws/             # AWS Lambda function (Go)
├── main.go            # Processes IoT messages, writes to S3
simulator/             # MQTT temperature simulator
├── main.go            # Publishes temp every 10s to IoT Core
terraform/             # Infrastructure as Code
├── main.tf            # AWS resource definitions
```

## Important Implementation Details

### Alert Threshold
- Threshold is **30°C** (configured in Lambda and highlighted in frontend)
- Alerts are only generated when temperature exceeds this value

### S3 Key Pattern
When adding new S3 operations, follow the time-partitioned pattern:
```
history/YYYY/MM/DD/HH/temp-{unix_timestamp}.json
alerts/YYYY/MM/DD/alert-{unix_timestamp}.json
```

### CORS Configuration
Backend CORS allows `http://localhost:5173` and `http://localhost:3000`. Update `main.go` if using different frontend ports.

### Go SDK Versions
- Uses AWS SDK v2 (not v1) for all AWS operations
- Uses `zap` for structured logging

### Frontend Chart
- Uses **Recharts** (not Chart.js) as specified
- Charts include both temperature line and alert threshold line (30°C, red dashed)

## Switching from Mock to Real AWS

To use real AWS services instead of mock data:

1. Set AWS credentials in environment or `~/.aws/credentials`
2. In `backend/handlers/*.go`, replace `mockService` calls with `iotService` or `s3Service` calls
3. Example in `temperature.go`:
   ```go
   // Replace:
   data := h.mockService.GetMockCurrentTemperature()

   // With:
   data, err := h.iotService.GetThingShadow(ctx)
   // Handle error...
   ```

## Deployment Modes

The backend supports multiple deployment modes (currently implemented):

1. **Local Mode** (default): Gin server runs directly
2. **Lambda Mode**: Uses Lambda adapter (placeholder - requires `gin-lambda` package)

Set `LAMBDA_MODE=true` environment variable to use Lambda mode.

## Environment Variables

**Backend:**
- `PORT` - Server port (default: 8080)
- `LAMBDA_MODE` - Run in Lambda mode (default: false)

**Frontend:**
- `VITE_API_BASE_URL` - Backend API URL (default: /api)

## AWS Resource Notes

- **Thing Name**: `cloudtemp-thing`
- **Topic**: `home/temperature`
- **S3 Bucket**: `cloudtemp-monitor`
- **Lambda Function**: `CloudTempProcessor`

See `docs/aws-setup.md` for manual AWS setup, or use Terraform in `terraform/`.
