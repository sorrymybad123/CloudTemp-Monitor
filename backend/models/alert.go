package models

import "time"

// Alert represents a temperature alert
type Alert struct {
	Temp      float64   `json:"temp"`
	Timestamp time.Time `json:"timestamp"`
}

// AlertsResponse is the response for /api/alerts
type AlertsResponse []Alert
