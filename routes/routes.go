package routes

import (
	"finance-dashboard-backend/controllers"
	"finance-dashboard-backend/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	api := router.Group("/api")

	api.POST("/register", controllers.Register)
	api.POST("/login", controllers.Login)

	records := api.Group("/records")
	records.Use(middleware.AuthMiddleware()) // yeh zaroori hai!

	records.POST("/", controllers.CreateRecord)
	records.GET("/", controllers.GetRecords)
	records.DELETE("/:id", middleware.AuthorizeRole("admin"), controllers.DeleteRecord)
}
