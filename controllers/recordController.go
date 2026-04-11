package controllers

import (
	"net/http"

	"finance-dashboard-backend/models"
	"finance-dashboard-backend/services"

	"github.com/gin-gonic/gin"
)

// @Summary Create record
// @Tags Records
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param record body models.Record true "Record data"
// @Success 200 {object} models.Record
// @Router /records [post]
func CreateRecord(c *gin.Context) {
	var record models.Record

	if err := c.ShouldBindJSON(&record); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	services.CreateRecord(record)

	c.JSON(http.StatusOK, record)
}

// @Summary Get records
// @Tags Records
// @Security BearerAuth
// @Success 200 {array} models.Record
// @Router /records [get]
func GetRecords(c *gin.Context) {
	records := services.GetAllRecords()
	c.JSON(http.StatusOK, records)
}

// @Summary Delete record
// @Tags Records
// @Security BearerAuth
// @Param id path string true "Record ID"
// @Success 200 {object} map[string]string
// @Router /records/{id} [delete]
func DeleteRecord(c *gin.Context) {
	id := c.Param("id")

	services.DeleteRecord(id)

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
