package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"stripe-subscription-go/internal/handlers"
	"stripe-subscription-go/internal/models"
)

func setupTestDB() *gorm.DB {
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
		panic(err)
	}
	db.Exec("TRUNCATE users, customers, subscriptions RESTART IDENTITY CASCADE")
	db.AutoMigrate(&models.User{}, &models.Customer{}, &models.Subscription{})
	return db
}

func TestCreateSubscription(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	db := setupTestDB()

	r.POST("/api/subscriptions", handlers.CreateSubscription(db))

	payload := map[string]interface{}{
		"customer_id": "cus_test123",
		"price_id":    "price_test123",
		"promo_code":  "",
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodPost, "/api/subscriptions", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestWebhookSubscriptionUpdated(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	db := setupTestDB()

	r.POST("/api/webhooks/stripe", handlers.StripeWebhook(db))

	payload := `{
		"id": "evt_test_webhook",
		"object": "event",
		"type": "customer.subscription.updated",
		"data": {"object": {"id": "sub_test123","status": "active"}}
	}`

	req, _ := http.NewRequest(http.MethodPost, "/api/webhooks/stripe", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
