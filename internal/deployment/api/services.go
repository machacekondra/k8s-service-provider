package api

import (
	"time"

	"github.com/dcm-project/k8s-service-provider/internal/deployment/models"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ServiceType defines model for ServiceType.
type ServiceType struct {
	Description *string                 `json:"description,omitempty"`
	Id          string                  `json:"id"`
	Name        string                  `json:"name"`
	Schema      *map[string]interface{} `json:"schema,omitempty"`

	// UiHints Optional hints for UI rendering (order, groups, widget types)
	UiHints *map[string]interface{} `json:"uiHints,omitempty"`
}

var servicesList = []ServiceType{
	{
		Id:          "e1582f5a-7489-4ab2-95b1-4fa5c9b2e11a",
		Name:        "container",
		Description: func() *string { s := "Kubernetes Pod resource"; return &s }(),
		Schema: func() *map[string]interface{} {
			s := map[string]interface{}{
				"image":    "string",
				"replicas": "integer",
				"ports":    "array",
			}
			return &s
		}(),
	},
	{
		Id:          "e1582f5a-7489-4a22-95b1-4fa5c9b2e11a",
		Name:        "vm",
		Description: func() *string { s := "Kubernetes VM resource"; return &s }(),
		Schema: func() *map[string]interface{} {
			s := map[string]interface{}{
				"cpu":    "string",
				"memory": "string",
				"os":     "string",
			}
			return &s
		}(),
	},
}

func (h *Handler) ListServices(c *gin.Context) {
	logger := h.logger.Named("api_handler").With(zap.String("endpoint", "list_services"))

	logger.Info("Listing available services", zap.Int("count", len(servicesList)))
	c.JSON(200, servicesList)
}

func (h *Handler) GetService(c *gin.Context) {
	logger := h.logger.Named("api_handler").With(zap.String("endpoint", "get_service"))

	serviceId := c.Param("id")

	for _, service := range servicesList {
		if service.Id == serviceId {
			logger.Info("Getting service", zap.String("service_id", serviceId))
			c.JSON(200, service)
			return
		}
	}

	logger.Error("Service not found", zap.String("service_id", serviceId))
	c.JSON(404, models.ErrorResponse{
		Code:      "SERVICE_NOT_FOUND",
		Message:   "Service not found",
		Timestamp: time.Now(),
	})
}

func (h *Handler) GetServiceSchema(c *gin.Context) {
	logger := h.logger.Named("api_handler").With(zap.String("endpoint", "get_service_schema"))

	serviceId := c.Param("id")

	for _, service := range servicesList {
		if service.Id == serviceId {
			logger.Info("Getting service schema", zap.String("service_id", serviceId))
			c.JSON(200, service.Schema)
			return
		}
	}

	logger.Error("Service not found", zap.String("service_id", serviceId))
	c.JSON(404, models.ErrorResponse{
		Code:      "SERVICE_NOT_FOUND",
		Message:   "Service not found",
		Timestamp: time.Now(),
	})
}
