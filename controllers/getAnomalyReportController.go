package controllers

import (
	"fmt"
	"inventory-reconsilation/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAnomalyReportHandler(c *gin.Context) {
	month := c.Param("month") // Format: YYYY-MM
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
