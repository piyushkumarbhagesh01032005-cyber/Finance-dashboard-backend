package repositories

import (
	"finance-dashboard-backend/config"
	"finance-dashboard-backend/models"
)

func CreateRecord(record models.Record) {
	config.DB.Create(&record)
}

func GetAllRecords() []models.Record {
	var records []models.Record
	config.DB.Find(&records)
	return records
}

func DeleteRecord(id uint) {
	config.DB.Delete(&models.Record{}, id)
}
