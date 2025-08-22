package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v79"
	"github.com/stripe/stripe-go/v79/subscription"
	"gorm.io/gorm"

	"stripe-subscription-go/internal/models"
	"stripe-subscription-go/internal/stripeclient"
)

type StripeClient interface {
	CreateSubscription(customerID, priceID, promoCode string) (string, error)
}
type CreateSubscriptionRequest struct {
	CustomerID uint   `json:"customer_id" binding:"required"`
	PriceID    string `json:"price_id" binding:"required"`
	PromoCode  string `json:"promo_code"`
}

func CreateSubscription(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateSubscriptionRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var cust models.Customer
		if err := db.First(&cust, req.CustomerID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "customer not found"})
			return
		}

		stripeclient.Init()
		ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()

		params := &stripe.SubscriptionParams{
			Customer: stripe.String(cust.StripeID),
			Items: []*stripe.SubscriptionItemsParams{{
				Price: stripe.String(req.PriceID),
			}},
		}
		if req.PromoCode != "" {
			params.Discounts = []*stripe.SubscriptionDiscountParams{{
				PromotionCode: stripe.String(req.PromoCode),
			}}
		}
		params.Context = ctx

		s, err := subscription.New(params)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}

		rec := models.Subscription{
			CustomerID:       cust.ID,
			StripeID:         s.ID,
			Status:           string(s.Status),
			CurrentPeriodEnd: time.Unix(s.CurrentPeriodEnd, 0),
		}
		if err := db.Create(&rec).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, rec)
	}
}
