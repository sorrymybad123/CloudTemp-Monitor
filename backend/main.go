package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/iotdataplane"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"cloudtemp-monitor/handlers"
	"cloudtemp-monitor/services"
)

func main() {
	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	// Check if using AWS services
	useAWS := os.Getenv("USE_AWS") == "true"

	// Initialize services
	var iotService *services.IoTService
	var s3Service *services.S3Service

	if useAWS {
		logger.Info("Initializing AWS services")
		// Initialize AWS config
		cfg, err := config.LoadDefaultConfig(context.Background())
		if err != nil {
			logger.Fatal("Failed to load AWS config", zap.Error(err))
		}

		// Initialize IoT service
		iotClient := iotdataplane.NewFromConfig(cfg)
		iotService = services.NewIoTService(iotClient, logger)

		// Initialize S3 service
		s3Client := s3.NewFromConfig(cfg)
		s3Service = services.NewS3Service(s3Client, logger)

		logger.Info("AWS services initialized successfully")
	} else {
		logger.Info("Running in mock mode (set USE_AWS=true to use real AWS)")
		iotService = services.NewIoTService(nil, logger)
		s3Service = services.NewS3Service(nil, logger)
	}

	mockService := services.NewMockService(logger)

	// Initialize handlers
	temperatureHandler := handlers.NewTemperatureHandler(iotService, s3Service, mockService, logger)
	alertHandler := handlers.NewAlertHandler(s3Service, mockService, logger)

	// Create Gin router
	router := gin.Default()

	// CORS middleware
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// API routes
	api := router.Group("/api")
	{
		temperature := api.Group("/temperature")
		{
			temperature.GET("/current", temperatureHandler.GetCurrent)
			temperature.GET("/history", temperatureHandler.GetHistory)
		}

		alerts := api.Group("/alerts")
		{
			alerts.GET("", alertHandler.GetAlerts)
		}
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		status := gin.H{"status": "ok", "mode": "mock"}
		if useAWS {
			status["mode"] = "aws"
		}
		c.JSON(http.StatusOK, status)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	modeDesc := "mock"
	if useAWS {
		modeDesc = "AWS"
	}
	logger.Info("Server starting", zap.String("port", port), zap.String("mode", modeDesc))

	if err := router.Run(":" + port); err != nil {
		logger.Fatal("Failed to start server", zap.Error(err))
	}
}
