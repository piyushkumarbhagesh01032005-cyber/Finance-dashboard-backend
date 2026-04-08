package services

import (
	"finance-dashboard-backend/config"
	"finance-dashboard-backend/models"
)

func DashboardSummary() map[string]float64 {

	var income float64
	var expense float64

	config.DB.Model(&models.Record{}).
		Where("type = ?", "income").
		Select("sum(amount)").
		Scan(&income)

	config.DB.Model(&models.Record{}).
		Where("type = ?", "expense").
		Select("sum(amount)").
		Scan(&expense)

	return map[string]float64{

		"total_income":  income,
		"total_expense": expense,
		"net_balance":   income - expense,
	}
}
