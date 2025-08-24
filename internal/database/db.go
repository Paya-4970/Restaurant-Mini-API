package database

import (
	"log"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"github.com/Paya-4970/API-Ecommerce/config"
	"github.com/Paya-4970/API-Ecommerce/internal/models"
)

var DB *gorm.DB

func InitDB(cfg config.Config) *gorm.DB {
	var err error
	DB, err = gorm.Open(mysql.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("cannot connect to database: %v", err)
	}
	if err := DB.AutoMigrate(
		&models.User{},
		&models.Restaurant{},
		&models.Product{},
	); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}
	return DB
}
