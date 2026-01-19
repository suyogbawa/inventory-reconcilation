package routes

import (
	"inventory-reconsilation/controllers"

	"github.com/gin-gonic/gin"
)

func ApiRoutes(router *gin.Engine) {
	api := router.Group("/api/inventory")
	api.GET("/anomalies/:month", controllers.GetAnomalyReportHandler)
	// api.POST("/import", controllers.ImportCSV) // Endpoint to trigger CSV load
}
