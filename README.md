# CloudTemp Monitor

云端温度监控系统（MVP）

A cloud-native temperature monitoring system built with React + TypeScript (frontend) and Go + Gin (backend), using AWS IoT Core, Lambda, and S3 for data collection and storage.

## 🏗️ Project Structure

```
cloudtemp-monitor/
├── backend/          # Go backend with Gin framework
│   ├── main.go
│   ├── handlers/     # API handlers
│   ├── services/     # AWS SDK services (IoT, S3, Mock)
│   └── models/       # Data models
├── frontend/         # React + TypeScript frontend
│   ├── src/
│   │   ├── components/  # React components
│   │   ├── services/    # API service layer
│   │   └── hooks/       # Zustand state management
├── lambda/           # AWS Lambda function
│   └── aws/          # IoT Rule Lambda (Go)
├── simulator/        # Temperature simulator (MQTT)
├── docker-compose.yml
└── README.md
```

## 🚀 Quick Start

### Prerequisites

- Go 1.21+
- Node.js 20+
- Docker (optional, for containerized deployment)

### Local Development

#### Backend

```bash
cd backend
go mod download
go run main.go
```

The backend will start on `http://localhost:8080`

#### Frontend

```bash
cd frontend
npm install
npm run dev
```

The frontend will start on `http://localhost:5173`

### Docker Compose

```bash
docker-compose up --build
```

Access the application at `http://localhost:5173`

## 📡 API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/temperature/current` | GET | Get current temperature |
| `/api/temperature/history?limit=360` | GET | Get temperature history |
| `/api/alerts?limit=100` | GET | Get temperature alerts |
| `/health` | GET | Health check |

## 🎯 Features

- **Real-time Dashboard**: Current temperature display with auto-refresh (10s)
- **Temperature Chart**: Historical temperature visualization (last hour)
- **Alert System**: High temperature alerts (>30°C) with highlighted display
- **Responsive Design**: Mobile-friendly UI with Tailwind CSS
- **State Management**: Zustand for efficient state handling

## 🔧 Configuration

### Environment Variables

**Backend:**
- `PORT`: Server port (default: 8080)
- `LAMBDA_MODE`: Run in Lambda mode (default: false)
- `AWS_REGION`: AWS region for services

**Frontend:**
- `VITE_API_BASE_URL`: Backend API URL (default: /api)

## 📊 Data Flow

```
[Simulator/Device]
    | MQTT (every 10s)
    v
AWS IoT Core
    ├─ Thing Shadow (current state)
    └─ IoT Rule → Lambda → S3 (history/alerts)
         |
         v
    [Go Backend API]
         |
         v
    [React Frontend]
```

## 🛠️ Development Notes

### Backend Architecture

- **Gin Framework**: Lightweight HTTP router
- **Zap Logging**: Structured logging
- **AWS SDK v2**: Modern AWS SDK with improved performance
- **CORS**: Configured for local development

### Frontend Architecture

- **React 18**: Latest React with concurrent features
- **TypeScript**: Full type safety
- **Vite**: Fast development server and build tool
- **Tailwind CSS**: Utility-first CSS framework
- **Recharts**: Chart library for data visualization
- **Zustand**: Lightweight state management
- **Axios**: HTTP client for API calls

### AWS Components (To be configured)

1. **IoT Core**
   - Thing: `cloudtemp-thing`
   - Topic: `home/temperature`
   - Thing Shadow: Stores current state

2. **S3 Bucket**
   - Bucket: `cloudtemp-monitor`
   - Prefixes: `history/YYYY/MM/DD/HH/`, `alerts/YYYY/MM/DD/`

3. **Lambda Function**
   - Triggered by IoT Rule via SQS
   - Writes to S3 (history and alerts)
   - Alert threshold: 30°C

## 🧪 Testing

### Backend (Mock Mode)

The backend currently uses mock data for local development. To test:

```bash
curl http://localhost:8080/api/temperature/current
curl http://localhost:8080/api/temperature/history?limit=10
curl http://localhost:8080/api/alerts?limit=10
```

## 📝 Next Steps

1. Set up AWS IoT Thing and configure certificates
2. Create IoT Rule to forward messages to SQS
3. Deploy Lambda function for S3 data storage
4. Create S3 bucket with proper IAM policies
5. Configure real AWS credentials in backend
6. Test end-to-end data flow

## 📄 License

MIT
