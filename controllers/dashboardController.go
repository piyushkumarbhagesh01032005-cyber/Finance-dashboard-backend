package controllers

import (
	"finance-dashboard-backend/services"

	"github.com/gin-gonic/gin"
)

func Dashboard(c *gin.Context) {

	data := services.DashboardSummary()

	c.JSON(200, data)
}
