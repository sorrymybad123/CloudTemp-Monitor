package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.uber.org/zap"
)

// TemperatureMessage represents the MQTT message from IoT Core
type TemperatureMessage struct {
	Temperature float64 `json:"temperature"`
	Timestamp   string  `json:"timestamp"`
}

// TemperatureReading represents a temperature reading for S3 storage
type TemperatureReading struct {
	Temp      float64   `json:"temp"`
	Timestamp time.Time `json:"timestamp"`
}

var (
	s3Client   *s3.Client
	bucketName string
	alertThreshold float64
	logger     *zap.Logger
)

func init() {
	var err error
	logger, err = zap.NewProduction()
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize logger: %v", err))
	}

	// Load AWS config
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		logger.Fatal("Failed to load AWS config", zap.Error(err))
	}

	// Initialize S3 client
	s3Client = s3.NewFromConfig(cfg)

	// Get environment variables
	bucketName = os.Getenv("S3_BUCKET_NAME")
	if bucketName == "" {
		bucketName = "cloudtemp-monitor"
	}

	thresholdStr := os.Getenv("ALERT_THRESHOLD")
	if thresholdStr == "" {
		alertThreshold = 30.0
	} else {
		fmt.Sscanf(thresholdStr, "%f", &alertThreshold)
	}

	logger.Info("Lambda initialized",
		zap.String("bucket", bucketName),
		zap.Float64("alert_threshold", alertThreshold))
}

func handleRequest(ctx context.Context, event events.SQSEvent) error {
	for _, record := range event.Records {
		// Parse SQS message body
		var msg TemperatureMessage
		if err := json.Unmarshal([]byte(record.Body), &msg); err != nil {
			logger.Error("Failed to parse message", zap.Error(err))
			continue
		}

		// Parse timestamp
		timestamp, err := time.Parse(time.RFC3339, msg.Timestamp)
		if err != nil {
			timestamp = time.Now().UTC()
		}

		reading := TemperatureReading{
			Temp:      msg.Temperature,
			Timestamp: timestamp,
		}

		// Write history to S3
		if err := writeHistory(ctx, reading); err != nil {
			logger.Error("Failed to write history", zap.Error(err))
			continue
		}

		// Check for alert
		if msg.Temperature > alertThreshold {
			if err := writeAlert(ctx, reading); err != nil {
				logger.Error("Failed to write alert", zap.Error(err))
			}
		}
	}

	return nil
}

func writeHistory(ctx context.Context, reading TemperatureReading) error {
	data, err := json.Marshal(reading)
	if err != nil {
		return fmt.Errorf("failed to marshal reading: %w", err)
	}

	key := fmt.Sprintf("history/%d/%02d/%02d/%02d/temp-%d.json",
		reading.Timestamp.Year(),
		reading.Timestamp.Month(),
		reading.Timestamp.Day(),
		reading.Timestamp.Hour(),
		reading.Timestamp.Unix(),
	)

	input := &s3.PutObjectInput{
		Bucket:      aws.String(bucketName),
		Key:         aws.String(key),
		Body:        strings.NewReader(string(data)),
		ContentType: aws.String("application/json"),
	}

	_, err = s3Client.PutObject(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to write to S3: %w", err)
	}

	logger.Info("History written", zap.String("key", key), zap.Float64("temp", reading.Temp))
	return nil
}

func writeAlert(ctx context.Context, reading TemperatureReading) error {
	data, err := json.Marshal(reading)
	if err != nil {
		return fmt.Errorf("failed to marshal alert: %w", err)
	}

	key := fmt.Sprintf("alerts/%d/%02d/%02d/alert-%d.json",
		reading.Timestamp.Year(),
		reading.Timestamp.Month(),
		reading.Timestamp.Day(),
		reading.Timestamp.Unix(),
	)

	input := &s3.PutObjectInput{
		Bucket:      aws.String(bucketName),
		Key:         aws.String(key),
		Body:        strings.NewReader(string(data)),
		ContentType: aws.String("application/json"),
	}

	_, err = s3Client.PutObject(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to write alert to S3: %w", err)
	}

	logger.Warn("Alert written", zap.String("key", key), zap.Float64("temp", reading.Temp))
	return nil
}

func main() {
	lambda.Start(handleRequest)
}
