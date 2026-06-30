package main

import (
	"fmt"

	"gorm.io/driver/postgres"

	"gorm.io/gorm"
)

var Database *gorm.DB

var urlDSN = "host=localhost user=postgres password=573636 dbname=godatabase port=5432 sslmode=disable"
var err error

func dbConnection() {

	db, err := gorm.Open(postgres.Open(urlDSN), &gorm.Config{})
	if err != nil {
		fmt.Println("DB connection error:", err)
		return // if you return, Database stays nil
	}

	Database = db // MUST assign here
	fmt.Println("Database connected ✅")

	

	

	db.AutoMigrate(&Employee{})
}
