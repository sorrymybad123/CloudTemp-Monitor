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

// AlertHandler handles alert-related API requests
type AlertHandler struct {
	s3Service   *services.S3Service
	mockService *services.MockService
	logger      *zap.Logger
}

// NewAlertHandler creates a new AlertHandler
func NewAlertHandler(s3 *services.S3Service, mock *services.MockService, logger *zap.Logger) *AlertHandler {
	return &AlertHandler{
		s3Service:   s3,
		mockService: mock,
		logger:      logger,
	}
}

// GetAlerts returns temperature alerts from S3
func (h *AlertHandler) GetAlerts(c *gin.Context) {
	// Parse query parameters
	limitStr := c.DefaultQuery("limit", "100")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Invalid limit parameter"})
		return
	}

	// Check if using AWS or mock via environment variable
	useAWS := os.Getenv("USE_AWS") == "true"

	if useAWS && h.s3Service != nil {
		// Use real AWS S3
		data, err := h.s3Service.GetAlerts(c.Request.Context(), limit)
		if err != nil {
			h.logger.Error("Failed to get alerts", zap.Error(err))
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusOK, data)
	} else {
		// Use mock data
		data := h.mockService.GetMockAlerts(limit)
		c.JSON(http.StatusOK, data)
	}
}
