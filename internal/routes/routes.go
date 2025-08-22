package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"stripe-subscription-go/internal/handlers"
	"stripe-subscription-go/internal/middleware"
)

func SetupRoutes(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	// Users + auth
	r.POST("/api/users", handlers.Register(db))
	r.POST("/api/login", handlers.Login(db))
	r.GET("/api/users/:id", handlers.GetUser(db))
	r.PATCH("/api/users/:id", handlers.PatchUser(db))
	r.DELETE("/api/users/:id", handlers.DeleteUser(db))

	// Stripe operations (protected)
	auth := r.Group("/api", middleware.AuthRequired())
	auth.POST("/customers", handlers.CreateCustomer(db))
	auth.POST("/subscriptions", handlers.CreateSubscription(db))

	// Tax
	r.GET("/api/tax", handlers.TaxCalc())

	// Webhooks
	r.POST("/api/webhooks/stripe", handlers.StripeWebhook(db))

	return r
}
