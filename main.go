package main

import (
	"fmt"
	"inventory-reconsilation/config"
	"inventory-reconsilation/routes"
	"inventory-reconsilation/services"

	"github.com/gin-gonic/gin"
)

func init() {
	err := config.Connect()
	if err != nil {
		fmt.Println("Database connection failed:", err)
		return
	}
	services.InitCSVToDBImport()
}
func main() {
	gin.SetMode(gin.DebugMode)
	r := gin.Default()
	routes.ApiRoutes(r)
	fmt.Println("Server running on port 8080")
	r.Run(":8080")
}
