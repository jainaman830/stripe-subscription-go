package db

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/stripe/stripe-go/v79"
)

func InitStripe() {
	// Load .env file if it exists
	_ = godotenv.Load()

	stripeKey := os.Getenv("STRIPE_SECRET_KEY")
	if stripeKey == "" {
		log.Fatal("❌ STRIPE_SECRET_KEY is not set in environment")
	}

	stripe.Key = stripeKey
	log.Println("✅ Stripe initialized")
}
