package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.uber.org/zap"

	"cloudtemp-monitor/models"
)

// S3Service handles interactions with Amazon S3
type S3Service struct {
	client *s3.Client
	logger *zap.Logger
	bucketName string
}

// NewS3Service creates a new S3Service
func NewS3Service(client *s3.Client, logger *zap.Logger) *S3Service {
	bucketName := "cloudtemp-monitor"
	if envBucket := ""; envBucket != "" {
		bucketName = envBucket
	}
	return &S3Service{
		client:     client,
		logger:     logger,
		bucketName: bucketName,
	}
}

// GetHistory retrieves temperature history from S3
func (s *S3Service) GetHistory(ctx context.Context, limit int) (models.HistoryResponse, error) {
	if s.client == nil {
		return nil, fmt.Errorf("S3 client not initialized")
	}

	// Build prefix for current hour to get recent data
	now := time.Now().UTC()
	prefix := fmt.Sprintf("history/%d/%02d/%02d/", now.Year(), now.Month(), now.Day())

	// List objects
	input := &s3.ListObjectsV2Input{
		Bucket: &s.bucketName,
		Prefix: &prefix,
	}

	result, err := s.client.ListObjectsV2(ctx, input)
	if err != nil {
		s.logger.Error("Failed to list S3 objects", zap.Error(err))
		return nil, fmt.Errorf("failed to list S3 objects: %w", err)
	}

	var readings []models.TemperatureReading

	// Read and parse each file
	for _, obj := range result.Contents {
		if len(readings) >= limit {
			break
		}

		// Get object content
		getInput := &s3.GetObjectInput{
			Bucket: &s.bucketName,
			Key:    obj.Key,
		}

		output, err := s.client.GetObject(ctx, getInput)
		if err != nil {
			s.logger.Warn("Failed to get S3 object", zap.String("key", *obj.Key), zap.Error(err))
			continue
		}
		defer output.Body.Close()

		body, err := io.ReadAll(output.Body)
		if err != nil {
			s.logger.Warn("Failed to read S3 object", zap.String("key", *obj.Key), zap.Error(err))
			continue
		}

		var reading models.TemperatureReading
		if err := json.Unmarshal(body, &reading); err != nil {
			s.logger.Warn("Failed to parse S3 object", zap.String("key", *obj.Key), zap.Error(err))
			continue
		}

		readings = append(readings, reading)
	}

	// Sort by timestamp (ascending)
	slices.SortFunc(readings, func(a, b models.TemperatureReading) int {
		return a.Timestamp.Compare(b.Timestamp)
	})

	// Apply limit
	if len(readings) > limit {
		readings = readings[len(readings)-limit:]
	}

	return readings, nil
}

// GetAlerts retrieves temperature alerts from S3
func (s *S3Service) GetAlerts(ctx context.Context, limit int) (models.AlertsResponse, error) {
	if s.client == nil {
		return nil, fmt.Errorf("S3 client not initialized")
	}

	// Build prefix for current day to get recent alerts
	now := time.Now().UTC()
	prefix := fmt.Sprintf("alerts/%d/%02d/%02d/", now.Year(), now.Month(), now.Day())

	// List objects
	input := &s3.ListObjectsV2Input{
		Bucket: &s.bucketName,
		Prefix: &prefix,
	}

	result, err := s.client.ListObjectsV2(ctx, input)
	if err != nil {
		s.logger.Error("Failed to list S3 objects", zap.Error(err))
		return nil, fmt.Errorf("failed to list S3 objects: %w", err)
	}

	var alerts []models.Alert

	// Read and parse each file
	for _, obj := range result.Contents {
		if len(alerts) >= limit {
			break
		}

		// Get object content
		getInput := &s3.GetObjectInput{
			Bucket: &s.bucketName,
			Key:    obj.Key,
		}

		output, err := s.client.GetObject(ctx, getInput)
		if err != nil {
			s.logger.Warn("Failed to get S3 object", zap.String("key", *obj.Key), zap.Error(err))
			continue
		}
		defer output.Body.Close()

		body, err := io.ReadAll(output.Body)
		if err != nil {
			s.logger.Warn("Failed to read S3 object", zap.String("key", *obj.Key), zap.Error(err))
			continue
		}

		var alert models.Alert
		if err := json.Unmarshal(body, &alert); err != nil {
			s.logger.Warn("Failed to parse S3 object", zap.String("key", *obj.Key), zap.Error(err))
			continue
		}

		alerts = append(alerts, alert)
	}

	// Sort by timestamp (descending - newest first)
	slices.SortFunc(alerts, func(a, b models.Alert) int {
		return b.Timestamp.Compare(a.Timestamp)
	})

	// Apply limit
	if len(alerts) > limit {
		alerts = alerts[:limit]
	}

	return alerts, nil
}

// WriteTemperature writes a temperature reading to S3
func (s *S3Service) WriteTemperature(ctx context.Context, reading models.TemperatureReading) error {
	if s.client == nil {
		return fmt.Errorf("S3 client not initialized")
	}

	// Build key with time partition
	key := fmt.Sprintf("history/%d/%02d/%02d/%02d/temp-%d.json",
		reading.Timestamp.Year(),
		reading.Timestamp.Month(),
		reading.Timestamp.Day(),
		reading.Timestamp.Hour(),
		reading.Timestamp.Unix(),
	)

	data, err := json.Marshal(reading)
	if err != nil {
		return fmt.Errorf("failed to marshal reading: %w", err)
	}

	input := &s3.PutObjectInput{
		Bucket: &s.bucketName,
		Key:    &key,
		Body:   strings.NewReader(string(data)),
	}

	_, err = s.client.PutObject(ctx, input)
	if err != nil {
		s.logger.Error("Failed to write temperature to S3", zap.Error(err))
		return fmt.Errorf("failed to write temperature to S3: %w", err)
	}

	return nil
}

// WriteAlert writes an alert to S3
func (s *S3Service) WriteAlert(ctx context.Context, alert models.Alert) error {
	if s.client == nil {
		return fmt.Errorf("S3 client not initialized")
	}

	// Build key with time partition
	key := fmt.Sprintf("alerts/%d/%02d/%02d/alert-%d.json",
		alert.Timestamp.Year(),
		alert.Timestamp.Month(),
		alert.Timestamp.Day(),
		alert.Timestamp.Unix(),
	)

	data, err := json.Marshal(alert)
	if err != nil {
		return fmt.Errorf("failed to marshal alert: %w", err)
	}

	input := &s3.PutObjectInput{
		Bucket: &s.bucketName,
		Key:    &key,
		Body:   strings.NewReader(string(data)),
	}

	_, err = s.client.PutObject(ctx, input)
	if err != nil {
		s.logger.Error("Failed to write alert to S3", zap.Error(err))
		return fmt.Errorf("failed to write alert to S3: %w", err)
	}

	return nil
}
