# API Documentation

## Base URL

- Local (Mock Mode): `http://localhost:8080/api`
- Local (AWS Mode): `http://localhost:8080/api`
- Production: `https://your-domain.com/api`

## Authentication

No authentication is required for MVP. Add JWT authentication in future versions.

## Response Format

### Success Response
```json
{
  "data": {}
}
```

### Error Response
```json
{
  "error": "Error message"
}
```

## Endpoints

### 1. Health Check

Check if the API is running.

**Request:**
```
GET /health
```

**Response (200 OK):**
```json
{
  "status": "ok",
  "mode": "mock"  // or "aws"
}
```

---

### 2. Get Current Temperature

Get the current temperature from IoT Thing Shadow.

**Request:**
```
GET /api/temperature/current
```

**Response (200 OK):**
```json
{
  "temp": "28.5",
  "timestamp": "2026-01-28T11:05:00Z"
}
```

**Error Responses:**
- `500 Internal Server Error`: Failed to retrieve temperature from AWS IoT

---

### 3. Get Temperature History

Get historical temperature data from S3.

**Request:**
```
GET /api/temperature/history?limit=360
```

**Query Parameters:**
| Parameter | Type | Default | Max | Description |
|-----------|-------|---------|------|-------------|
| limit | integer | 360 | 1000 | Number of readings to return |

**Response (200 OK):**
```json
[
  {
    "temp": 27.8,
    "timestamp": "2026-01-28T10:05:00Z"
  },
  {
    "temp": 28.0,
    "timestamp": "2026-01-28T10:05:10Z"
  }
]
```

**Notes:**
- Readings are sorted by timestamp in ascending order
- Each reading represents a 10-second interval
- 360 readings = 1 hour of data

**Error Responses:**
- `400 Bad Request`: Invalid limit parameter
- `500 Internal Server Error`: Failed to retrieve data from AWS S3

---

### 4. Get Alerts

Get temperature alerts from S3.

**Request:**
```
GET /api/alerts?limit=100
```

**Query Parameters:**
| Parameter | Type | Default | Max | Description |
|-----------|-------|---------|------|-------------|
| limit | integer | 100 | - | Number of alerts to return |

**Response (200 OK):**
```json
[
  {
    "temp": 31.2,
    "timestamp": "2026-01-28T11:05:30Z"
  },
  {
    "temp": 32.5,
    "timestamp": "2026-01-28T10:55:10Z"
  }
]
```

**Notes:**
- Alerts are sorted by timestamp in descending order (newest first)
- Alerts are generated when temperature exceeds 30°C
- Alert threshold is configurable

**Error Responses:**
- `400 Bad Request`: Invalid limit parameter
- `500 Internal Server Error`: Failed to retrieve data from AWS S3

---

## Rate Limiting

No rate limiting in MVP. Add in future versions.

## CORS

The API supports CORS for the following origins:
- `http://localhost:5173` (Vite dev server)
- `http://localhost:3000`

## Usage Examples

### cURL

```bash
# Health check
curl http://localhost:8080/health

# Current temperature
curl http://localhost:8080/api/temperature/current

# Last hour of temperature history
curl http://localhost:8080/api/temperature/history?limit=360

# Last 50 alerts
curl http://localhost:8080/api/alerts?limit=50
```

### JavaScript (fetch)

```javascript
// Current temperature
const response = await fetch('http://localhost:8080/api/temperature/current');
const data = await response.json();
console.log(data.temp); // "28.5"

// Temperature history
const response = await fetch('http://localhost:8080/api/temperature/history?limit=100');
const data = await response.json();
data.forEach(reading => console.log(reading.temp, reading.timestamp));
```

### Python (requests)

```python
import requests

# Current temperature
response = requests.get('http://localhost:8080/api/temperature/current')
data = response.json()
print(data['temp'])  # "28.5"

# Temperature history
response = requests.get('http://localhost:8080/api/temperature/history', params={'limit': 100})
data = response.json()
for reading in data:
    print(reading['temp'], reading['timestamp'])
```
