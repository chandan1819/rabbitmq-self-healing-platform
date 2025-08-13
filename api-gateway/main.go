package main

import (
	"log"
	"os"

	"api-gateway/internal/auth"
	"api-gateway/internal/handlers"
	"github.com/gin-gonic/gin"
)

// @title RabbitMQ Anomaly Detection API
// @version 1.0
// @description API Gateway for RabbitMQ Anomaly Detection and Self-Healing System
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.example.com/support
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// Initialize Gin router
	router := gin.Default()

	// Get JWT secret from environment or use default
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "your-secret-key-change-in-production"
		log.Println("Warning: Using default JWT secret. Set JWT_SECRET environment variable in production.")
	}

	// Initialize auth middleware
	authMiddleware := auth.NewAuthMiddleware(jwtSecret)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authMiddleware)
	metricsHandler := handlers.NewMetricsHandler()
	anomaliesHandler := handlers.NewAnomaliesHandler()
	actionsHandler := handlers.NewActionsHandler()

	// Add CORS middleware
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "api-gateway",
			"version": "1.0.0",
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Authentication routes (public)
		auth := v1.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.GET("/profile", authMiddleware.Authenticate(), authHandler.GetProfile)
			auth.POST("/refresh", authMiddleware.Authenticate(), authHandler.RefreshToken)
		}

		// Protected routes
		protected := v1.Group("/")
		protected.Use(authMiddleware.Authenticate())
		{
			// Metrics endpoints
			metrics := protected.Group("/metrics")
			{
				metrics.GET("", metricsHandler.GetMetrics)
			}

			// Cluster endpoints
			cluster := protected.Group("/cluster")
			{
				cluster.GET("/health", metricsHandler.GetClusterHealth)
			}

			// Anomalies endpoints
			anomalies := protected.Group("/anomalies")
			{
				anomalies.GET("", anomaliesHandler.GetAnomalies)
				anomalies.GET("/:id", anomaliesHandler.GetAnomalyByID)
				anomalies.GET("/stats", anomaliesHandler.GetAnomalyStats)
			}

			// Actions endpoints
			actions := protected.Group("/actions")
			{
				actions.GET("", actionsHandler.GetActions)
				actions.GET("/:id", actionsHandler.GetActionByID)
				actions.GET("/stats", actionsHandler.GetActionStats)
				
				// Require operator or admin role for triggering actions
				actions.POST("/trigger", 
					authMiddleware.RequireRole("operator"), 
					actionsHandler.TriggerAction)
			}
		}
	}

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting API Gateway on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}