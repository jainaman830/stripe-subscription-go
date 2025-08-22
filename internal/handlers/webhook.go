package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v79"
	"github.com/stripe/stripe-go/v79/webhook"
	"gorm.io/gorm"

	"stripe-subscription-go/internal/models"
	"stripe-subscription-go/pkg/retry"
)

func StripeWebhook(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		payload, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
			return
		}
		sig := c.GetHeader("Stripe-Signature")
		ws := os.Getenv("STRIPE_WEBHOOK_SECRET")
		if ws == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "webhook secret not configured"})
			return
		}
		event, err := webhook.ConstructEvent(payload, sig, ws)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid signature"})
			return
		}

		switch event.Type {
		case "customer.subscription.updated":
			var s stripe.Subscription
			if err := json.Unmarshal(event.Data.Raw, &s); err != nil {
				c.Status(http.StatusOK)
				log.Printf("unmarshal error: %v", err)
				return
			}
			_ = retry.Do(3, 300*time.Millisecond, func() error {
				return db.Model(&models.Subscription{}).
					Where("stripe_id = ?", s.ID).
					Updates(map[string]interface{}{
						"status":             s.Status,
						"current_period_end": time.Unix(s.CurrentPeriodEnd, 0),
					}).Error
			})
			c.Status(http.StatusOK)
		case "customer.subscription.deleted":
			var s stripe.Subscription
			if err := json.Unmarshal(event.Data.Raw, &s); err != nil {
				c.Status(http.StatusOK)
				log.Printf("unmarshal error: %v", err)
				return
			}
			_ = retry.Do(3, 300*time.Millisecond, func() error {
				return db.Model(&models.Subscription{}).
					Where("stripe_id = ?", s.ID).
					Update("status", "canceled").Error
			})
			c.Status(http.StatusOK)
		default:
			c.Status(http.StatusOK)
		}
	}
}
