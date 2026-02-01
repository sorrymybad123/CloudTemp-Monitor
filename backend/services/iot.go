package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/iotdataplane"
	"go.uber.org/zap"

	"cloudtemp-monitor/models"
)

// IoTService handles interactions with AWS IoT Core
type IoTService struct {
	client *iotdataplane.Client
	logger *zap.Logger
	thingName string
}

// NewIoTService creates a new IoTService
func NewIoTService(client *iotdataplane.Client, logger *zap.Logger) *IoTService {
	thingName := "cloudtemp-thing"
	if envThing := ""; envThing != "" {
		thingName = envThing
	}
	return &IoTService{
		client:    client,
		logger:    logger,
		thingName: thingName,
	}
}

// GetThingShadow retrieves the current state from IoT Thing Shadow
func (s *IoTService) GetThingShadow(ctx context.Context) (*models.CurrentTemperatureResponse, error) {
	if s.client == nil {
		return nil, fmt.Errorf("IoT client not initialized")
	}

	input := &iotdataplane.GetThingShadowInput{
		ThingName: &s.thingName,
	}

	output, err := s.client.GetThingShadow(ctx, input)
	if err != nil {
		s.logger.Error("Failed to get thing shadow", zap.Error(err))
		return nil, fmt.Errorf("failed to get thing shadow: %w", err)
	}

	var shadow models.ThingShadow
	if err := json.Unmarshal(output.Payload, &shadow); err != nil {
		s.logger.Error("Failed to unmarshal shadow", zap.Error(err))
		return nil, fmt.Errorf("failed to parse shadow data: %w", err)
	}

	return &models.CurrentTemperatureResponse{
		Temp:      fmt.Sprintf("%.1f", shadow.State.Reported.Temperature),
		Timestamp: shadow.State.Reported.Timestamp,
	}, nil
}

// UpdateThingShadow updates the thing shadow with new temperature data
func (s *IoTService) UpdateThingShadow(ctx context.Context, temperature float64) error {
	if s.client == nil {
		return fmt.Errorf("IoT client not initialized")
	}

	payload := map[string]interface{}{
		"state": map[string]interface{}{
			"reported": map[string]interface{}{
				"temperature": temperature,
				"timestamp":   time.Now().UTC().Format(time.RFC3339),
			},
		},
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	input := &iotdataplane.UpdateThingShadowInput{
		ThingName: &s.thingName,
		Payload:   payloadBytes,
	}

	_, err = s.client.UpdateThingShadow(ctx, input)
	if err != nil {
		s.logger.Error("Failed to update thing shadow", zap.Error(err))
		return fmt.Errorf("failed to update thing shadow: %w", err)
	}

	return nil
}
