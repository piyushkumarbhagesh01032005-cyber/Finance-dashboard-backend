package config

import (
	"finance-dashboard-backend/models"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := "host=localhost user=postgres password=piyush@6395 dbname=backend port=5433 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	DB = db

	db.AutoMigrate(
		&models.User{},
		&models.Record{},
	)

	fmt.Println("Database Connected successfully!")
}
