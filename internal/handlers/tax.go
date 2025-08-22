package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/customer"
	"github.com/stripe/stripe-go/v81/tax/calculation"
)

// Optional fallback tax rates
var countryTax = map[string]float64{
	"US": 0.07,
	"IN": 0.18,
	"GB": 0.20,
	"DE": 0.19,
	"FR": 0.20,
}

func TaxCalc() gin.HandlerFunc {
	return func(c *gin.Context) {
		customerID := c.Query("customer_id")
		amountStr := c.Query("amount")
		country := c.Query("country")

		if customerID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "customer_id is required"})
			return
		}
		if amountStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "amount is required"})
			return
		}

		amount, err := strconv.ParseInt(amountStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid amount"})
			return
		}

		// Check if customer has address
		cust, err := customer.Get(customerID, nil)
		if err != nil || (cust.Address == nil && cust.Shipping == nil) {
			// fallback to static tax
			rate := countryTax[country]
			if rate == 0 {
				rate = 0.0
			}
			tax := float64(amount) * rate
			c.JSON(http.StatusOK, gin.H{
				"customer": customerID,
				"amount":   amount,
				"tax":      tax,
				"total":    float64(amount) + tax,
				"note":     "Fallback tax used: no address found for Stripe Tax",
			})
			return
		}

		// Stripe Tax Calculation
		params := &stripe.TaxCalculationParams{
			Currency: stripe.String("usd"),
			Customer: stripe.String(customerID),
			LineItems: []*stripe.TaxCalculationLineItemParams{
				{Amount: stripe.Int64(amount), Reference: stripe.String("item1")},
			},
		}

		calc, err := calculation.New(params)
		if err != nil {
			// fallback if Stripe Tax inactive
			rate := countryTax[country]
			tax := float64(amount) * rate
			c.JSON(http.StatusOK, gin.H{
				"customer": customerID,
				"amount":   amount,
				"tax":      tax,
				"total":    float64(amount) + tax,
				"note":     "Fallback tax used: Stripe Tax error - " + err.Error(),
			})
			return
		}

		tax := calc.AmountTotal - amount
		c.JSON(http.StatusOK, gin.H{
			"customer": customerID,
			"amount":   amount,
			"currency": calc.Currency,
			"tax":      tax,
			"total":    calc.AmountTotal,
		})
	}
}
