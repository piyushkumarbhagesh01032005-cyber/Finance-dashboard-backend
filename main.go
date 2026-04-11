// @title Finance Dashboard API
// @version 1.0
// @description API for managing financial records and user authentication.
// @host localhost:8080
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

package main

import (
	"finance-dashboard-backend/config"
	_ "finance-dashboard-backend/docs"
	"finance-dashboard-backend/routes"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {

	config.ConnectDB()

	router := gin.Default()

	router.GET("/", func(c *gin.Context) {
		c.String(200, "Server is running! Visit /api endpoints for API.")
	})

	// Swagger endpoint
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler,
		ginSwagger.DefaultModelsExpandDepth(-1),
	))

	routes.SetupRoutes(router)

	router.Run(":8080")
}
