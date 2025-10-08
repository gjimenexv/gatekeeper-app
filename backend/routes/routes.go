package routes

import (
	"gatekeeper/controllers"
	"gatekeeper/middleware"
	"gatekeeper/models"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Initialize controllers
	authController := controllers.NewAuthController()
	entryRequestController := controllers.NewEntryRequestController()
	validationController := controllers.NewValidationController()

	// Public routes
	api := r.Group("/api")
	{
		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authController.Register)
			auth.POST("/login", authController.Login)
			auth.GET("/verify-email", authController.VerifyEmail)
			auth.POST("/forgot-password", authController.ForgotPassword)
			auth.POST("/reset-password", authController.ResetPassword)
		}

		// Guest entry request (public)
		api.POST("/guest-request", entryRequestController.SubmitGuestRequest)
	}

	// Protected routes
	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		// Profile routes
		protected.GET("/profile", authController.GetProfile)

		// Landlord routes
		landlord := protected.Group("/landlord")
		landlord.Use(middleware.RequireRole(models.RoleLandlord))
		{
			// Entry requests
			landlord.POST("/entry-requests", entryRequestController.CreateEntryRequest)
			landlord.GET("/entry-requests", entryRequestController.GetEntryRequests)
			landlord.GET("/entry-requests/:id", entryRequestController.GetEntryRequest)
			landlord.POST("/entry-requests/:id/approve", entryRequestController.ApproveEntryRequest)
			landlord.POST("/entry-requests/:id/deny", entryRequestController.DenyEntryRequest)
			landlord.POST("/entry-requests/:id/revoke", entryRequestController.RevokeQRCode)

			// Analytics and logs
			landlord.GET("/analytics", validationController.GetAnalytics)
			landlord.GET("/entry-logs", validationController.GetEntryLogs)
		}

		// Security routes
		security := protected.Group("/security")
		security.Use(middleware.RequireRole(models.RoleSecurity))
		{
			security.POST("/validate-qr", validationController.ValidateQRCode)
			security.GET("/entry-logs", validationController.GetEntryLogs)
		}
	}

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}
