package services

import (
	"finance-dashboard-backend/models"
	"finance-dashboard-backend/repositories"
	"strconv"
)

func CreateRecord(record models.Record) {
	repositories.CreateRecord(record)
}

func GetAllRecords() []models.Record {
	return repositories.GetAllRecords()
}

func DeleteRecord(id string) {
	uintID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {

		return
	}
	repositories.DeleteRecord(uint(uintID))
}

func GetDashboard() map[string]interface{} {
	records := GetAllRecords()
	return map[string]interface{}{
		"total_records": len(records),
	}
}
