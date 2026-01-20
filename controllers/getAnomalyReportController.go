package controllers

import (
	"fmt"
	"inventory-reconsilation/config"
	"inventory-reconsilation/models"
	"inventory-reconsilation/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetAnomalyReportHandler handles the GET /api/inventory/anomalies endpoint
func GetAnomalyReportHandler(c *gin.Context) {
	month := c.Query("month") // Format: YYYY-MM
	if month == "" {
		fmt.Println("month parameter is required")
		c.JSON(http.StatusBadRequest, gin.H{"error": "month parameter is required (YYYY-MM)"})
		return
	}

	reports, err := services.GetAnomalyReport(month)
	if err != nil {
		fmt.Println("Error fetching anomaly report:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch anomaly report"})
		return
	}

	c.JSON(http.StatusOK, reports)
}

// using view and SP -  GetInventoryAnomaliesHandler2 handles the GET /api/inventory/anomalies2 endpoint
func GetInventoryAnomaliesHandler2(c *gin.Context) {
	month := c.Query("month") // YYYY-MM
	if month == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "month query param is required (YYYY-MM)",
		})
		return
	}

	var reports []models.AnomalyReportModel

	// Stored Procedure call using existing gorm DB object
	err := config.DB.
		Raw("CALL CalculateAnomalies(?)", month).
		Scan(&reports).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to fetch anomaly report",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, reports)

}
