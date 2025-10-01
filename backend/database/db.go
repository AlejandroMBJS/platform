package database

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"backend/models"
)

var DB *gorm.DB

func Connect() {
	var err error
	DB, err = gorm.Open(sqlite.Open("dev.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	log.Println("Database connected")
}

func Migrate() {
	err := DB.AutoMigrate(
		&models.VacationRequest{},
		&models.FundRequest{},
		&models.GeneralRequest{},
	)
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
	log.Println("Database migrated successfully")
}
