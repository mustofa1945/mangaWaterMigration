package config

import (
	"fmt"
	"log"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	
	dsn := fmt.Sprintf(
	"%s:%s@tcp(%s:%s)/%s?parseTime=true",
	ENV.DBUser,
	ENV.DBPass,
	ENV.DBHost,
	ENV.DBPort,
	ENV.DBName,
)


	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("Database connection failed")
	}

	DB = database
}
