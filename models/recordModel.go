package models

import (
	"time"

	"gorm.io/gorm"
)

type Record struct {
	gorm.Model
	Amount      float64   `json:"amount" gorm:"not null"`
	Type        string    `json:"type" gorm:"not null"`
	Category    string    `json:"category" gorm:"not null; check:type IN ('income', 'expense')"`
	Date        time.Time `json:"date" gorm:"not null"`
	Description string    `json:"description" gorm:"type:text"`
	UserID      uint      `json:"user_id" gorm:"not null;index"`
}
