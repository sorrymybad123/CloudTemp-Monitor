package services

import (
	"fmt"
	"math"
	"time"

	"go.uber.org/zap"

	"cloudtemp-monitor/models"
)

// MockService provides mock data for local development and testing
type MockService struct {
	logger *zap.Logger
}

// NewMockService creates a new MockService
func NewMockService(logger *zap.Logger) *MockService {
	return &MockService{logger: logger}
}

// GetMockCurrentTemperature returns mock current temperature
func (s *MockService) GetMockCurrentTemperature() *models.CurrentTemperatureResponse {
	now := time.Now().UTC()
	// Generate a realistic temperature (20-35°C)
	temp := 20 + math.Sin(float64(now.Unix())/60)*10 + float64(now.Unix()%5)

	return &models.CurrentTemperatureResponse{
		Temp:      fmt.Sprintf("%.1f", temp),
		Timestamp: now.Format(time.RFC3339),
	}
}

// GetMockHistory returns mock temperature history
func (s *MockService) GetMockHistory(limit int) models.HistoryResponse {
	now := time.Now().UTC()
	readings := make([]models.TemperatureReading, limit)

	for i := 0; i < limit; i++ {
		timestamp := now.Add(time.Duration(i-limit) * 10 * time.Second)
		// Generate a realistic temperature with sine wave pattern
		temp := 25 + math.Sin(float64(timestamp.Unix())/300)*5 + float64(timestamp.Unix()%3-1)

		readings[i] = models.TemperatureReading{
			Temp:      temp,
			Timestamp: timestamp,
		}
	}

	return readings
}

// GetMockAlerts returns mock alerts
func (s *MockService) GetMockAlerts(limit int) models.AlertsResponse {
	now := time.Now().UTC()
	alerts := make([]models.Alert, 0, limit)

	// Generate some alerts in the past few minutes
	for i := 0; i < limit; i++ {
		timestamp := now.Add(time.Duration(-i*180) * time.Second) // Every 3 minutes
		temp := 30.0 + float64(i%5)*0.5 // Above threshold

		alerts = append(alerts, models.Alert{
			Temp:      temp,
			Timestamp: timestamp,
		})
	}

	return alerts
}
