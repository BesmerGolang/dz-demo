package db

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(dsn string) *gorm.DB {
	dsnString := dsn
	if dsn == "" {
		log.Fatal("invalid dsn")
	}
	db, err := gorm.Open(postgres.Open(dsnString), &gorm.Config{})
	if err != nil {
		log.Fatal("error to connect db")
	}
	log.Println("DB OK")
	return db
}
