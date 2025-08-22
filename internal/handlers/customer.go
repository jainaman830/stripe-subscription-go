package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v79"
	"github.com/stripe/stripe-go/v79/customer"
	"gorm.io/gorm"

	"stripe-subscription-go/internal/models"
	"stripe-subscription-go/internal/stripeclient"
)

type CreateCustomerRequest struct {
	UserID uint   `json:"user_id" binding:"required"`
	Name   string `json:"name"`
	Email  string `json:"email"`
}

func CreateCustomer(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateCustomerRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		stripeclient.Init()
		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		params := &stripe.CustomerParams{
			Name:  stripe.String(req.Name),
			Email: stripe.String(req.Email),
			Address: &stripe.AddressParams{
				Line1:      stripe.String("123 Main St"),
				City:       stripe.String("San Francisco"),
				State:      stripe.String("CA"),
				PostalCode: stripe.String("94111"),
				Country:    stripe.String("US"),
			},
		}
		params.Context = ctx
		cust, err := customer.New(params)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		rec := models.Customer{UserID: req.UserID, StripeID: cust.ID}
		if err := db.Create(&rec).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, rec)
	}
}
