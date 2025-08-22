package main

import (
	"log"
	"os"

	"stripe-subscription-go/internal/db"
	"stripe-subscription-go/internal/models"
	"stripe-subscription-go/internal/routes"
)

func main() {
	// Connect Postgres
	database, err := db.Connect()
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	// Run migrations
	database.AutoMigrate(&models.User{}, &models.Customer{}, &models.Subscription{})

	// Init Stripe
	db.InitStripe()

	// Setup Gin routes
	r := routes.SetupRoutes(database)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
}
