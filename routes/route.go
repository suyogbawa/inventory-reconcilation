package routes

import (
	"inventory-reconsilation/controllers"

	"github.com/gin-gonic/gin"
)

func ApiRoutes(router *gin.Engine) {
	api := router.Group("/api/inventory")
	api.GET("/anomalies", controllers.GetAnomalyReportHandler)

	api.GET("/anomalies2", controllers.GetInventoryAnomaliesHandler2)

	// api.POST("/import", controllers.ImportCSV) // Endpoint to trigger CSV load
}
