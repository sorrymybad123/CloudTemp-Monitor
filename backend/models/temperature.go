package models

import "time"

// TemperatureReading represents a single temperature reading
type TemperatureReading struct {
	Temp      float64   `json:"temp"`
	Timestamp time.Time `json:"timestamp"`
}

// CurrentTemperatureResponse is the response for /api/temperature/current
type CurrentTemperatureResponse struct {
	Temp      string `json:"temp"`
	Timestamp string `json:"timestamp"`
}

// HistoryResponse is the response for /api/temperature/history
type HistoryResponse []TemperatureReading

// ThingShadow represents the AWS IoT Thing Shadow structure
type ThingShadow struct {
	State struct {
		Reported struct {
			Temperature float64 `json:"temperature"`
			Timestamp   string  `json:"timestamp"`
		} `json:"reported"`
	} `json:"state"`
	Timestamp int64 `json:"timestamp"`
	Version   int    `json:"version"`
}

// ErrorResponse is the standard error response format
type ErrorResponse struct {
	Error string `json:"error"`
}
