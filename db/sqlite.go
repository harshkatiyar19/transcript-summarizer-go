package db

import (
	"example/web-service-gin/envVar"
	"example/web-service-gin/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var Db *gorm.DB

func InitDatabase() {
	var err error
	Db, err = gorm.Open(sqlite.Open(envVar.LoadConfig().DbUrl), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	// AutoMigrate will create/update tables based on models
	if err = Db.AutoMigrate(&models.User{}, &models.Summary{}); err != nil {
		panic("failed to migrate database")
	}
}
