package config

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDatabase(cfg *Config) *gorm.DB {

	dns:= cfg.Dsn

	db, err := gorm.Open(postgres.Open(dns), &gorm.Config{
		TranslateError: true, // only development environment
	})

	if err != nil {
		panic("failed to connect database")
	} else {
		fmt.Println("Connected to database......")
	}

	return db
}
