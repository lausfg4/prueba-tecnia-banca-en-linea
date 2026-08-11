package routes

import (
	"database/sql"
	"net/http"

	"bank-backend/config"
	"bank-backend/controllers"
	"bank-backend/middleware"
	"bank-backend/services"

	"github.com/gin-gonic/gin"
	tb "github.com/tigerbeetle/tigerbeetle-go"
)

func SetupRouter(cfg *config.Config, db *sql.DB, tbClient tb.Client) *gin.Engine {
	r := gin.Default()

	// Global Security Headers
	r.Use(middleware.SecurityHeadersMiddleware())

	// Global API Rate Limiter
	r.Use(middleware.RateLimitMiddleware())

	// Strict CORS Middleware to allow requests only from specific frontend
	r.Use(func(c *gin.Context) {
		// Use environment variable if available, otherwise default to local dev server
		allowedOrigin := "http://localhost:5173"
		if cfg.FrontendURL != "" {
			allowedOrigin = cfg.FrontendURL
		}

		c.Writer.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "banking-backend",
		})
	})

	mcpService := services.NewMCPService(cfg, db, tbClient)

	authController := controllers.NewAuthController(cfg, db, tbClient)
	transactionController := controllers.NewTransactionController(db, tbClient)
	chatController := controllers.NewChatController(cfg, db, tbClient, mcpService)

	// Public Authentication Routes
	authGroup := r.Group("/api/auth")
	authGroup.Use(middleware.StrictRateLimitMiddleware()) // Protect against brute force
	{
		authGroup.POST("/register", authController.Register)
		authGroup.POST("/login", authController.Login)
	}

	// Protected Routes (Require valid JWT)
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware(cfg))
	{
		// Profile
		protected.GET("/auth/me", authController.GetProfile)
		protected.GET("/users/profile", authController.GetProfile)

		// Financial Transactions
		protected.GET("/account/balance", transactionController.GetBalance)
		protected.GET("/account/history", transactionController.GetHistory)
		protected.POST("/transactions/deposit", transactionController.Deposit)
		protected.POST("/transactions/withdraw", transactionController.Withdraw)
		protected.POST("/transactions/transfer", transactionController.Transfer)

		// Chatbot AI
		protected.POST("/chat", chatController.Chat)
		protected.POST("/chat/confirm", chatController.ConfirmTransaction)
	}

	return r
}
