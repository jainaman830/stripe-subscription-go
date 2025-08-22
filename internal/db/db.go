package db

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect() (*gorm.DB, error) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		// fallback if DB_DSN not set
		host := "localhost"
		user := "postgres"
		password := "postgres"
		dbname := "stripe_subscriptions"
		port := "5432"

		dsn = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
			host, user, password, dbname, port)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Printf("❌ Failed to connect to Postgres: %v", err)
		return nil, err
	}

	log.Println("✅ Connected to Postgres")
	return db, nil
}
