package handlers

import (
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"cloudtemp-monitor/models"
	"cloudtemp-monitor/services"
)

// TemperatureHandler handles temperature-related API requests
type TemperatureHandler struct {
	iotService  *services.IoTService
	s3Service   *services.S3Service
	mockService *services.MockService
	logger      *zap.Logger
}

// NewTemperatureHandler creates a new TemperatureHandler
func NewTemperatureHandler(iot *services.IoTService, s3 *services.S3Service, mock *services.MockService, logger *zap.Logger) *TemperatureHandler {
	return &TemperatureHandler{
		iotService:  iot,
		s3Service:   s3,
		mockService: mock,
		logger:      logger,
	}
}

// GetCurrent returns current temperature from IoT Thing Shadow
func (h *TemperatureHandler) GetCurrent(c *gin.Context) {
	// Check if using AWS or mock via environment variable
	useAWS := os.Getenv("USE_AWS") == "true"

	if useAWS && h.iotService != nil {
		// Use real AWS IoT
		data, err := h.iotService.GetThingShadow(c.Request.Context())
		if err != nil {
			h.logger.Error("Failed to get current temperature", zap.Error(err))
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusOK, data)
	} else {
		// Use mock data
		data := h.mockService.GetMockCurrentTemperature()
		c.JSON(http.StatusOK, data)
	}
}

// GetHistory returns temperature history from S3
func (h *TemperatureHandler) GetHistory(c *gin.Context) {
	// Parse query parameters
	limitStr := c.DefaultQuery("limit", "360")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Invalid limit parameter"})
		return
	}

	// Enforce maximum limit
	if limit > 1000 {
		limit = 1000
	}

	// Check if using AWS or mock via environment variable
	useAWS := os.Getenv("USE_AWS") == "true"

	if useAWS && h.s3Service != nil {
		// Use real AWS S3
		data, err := h.s3Service.GetHistory(c.Request.Context(), limit)
		if err != nil {
			h.logger.Error("Failed to get temperature history", zap.Error(err))
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusOK, data)
	} else {
		// Use mock data
		data := h.mockService.GetMockHistory(limit)
		c.JSON(http.StatusOK, data)
	}
}
