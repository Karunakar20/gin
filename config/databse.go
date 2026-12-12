package config

import (

    "gin/models"

    "gorm.io/driver/postgres"
    "gorm.io/gorm"

	"fmt"
	"gin/utils"
)

var DB *gorm.DB

func ConnectDatabase() {
    dsn := "host=localhost user=postgres password=postgres dbname=gin_db port=5432 sslmode=disable"

    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
		fmt.Println("Failed to connect to database:", err)
        utils.Logger.Fatal("Failed to connect to database:", err)
    }

    utils.Logger.Println("Database connection established successfully.")
    DB = db

    // Run migrations
    err = DB.AutoMigrate(models.AllModels()...)

    if err != nil {
		fmt.Println("Database migration failed:", err)
        utils.Logger.Fatal("Database migration failed:", err)
    }

    utils.Logger.Println("Database connected and migrated successfully!")
}