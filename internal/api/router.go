package api

import (
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func SetupRouter(handler *Handler) *gin.Engine {
	// Set Gin to release mode
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()

	// Middleware
	router.Use(gin.Recovery())
	router.Use(LoggingMiddleware())
	router.Use(CORSMiddleware())

	// Health check
	router.GET("/health", handler.HealthCheck)

	// API routes
	router.POST("/reward", handler.CreateReward)
	router.GET("/today-stocks/:userId", handler.GetTodayStocks)
	router.GET("/historical-inr/:userId", handler.GetHistoricalINR)
	router.GET("/stats/:userId", handler.GetStats)
	router.GET("/portfolio/:userId", handler.GetPortfolio)

	return router
}

// LoggingMiddleware logs HTTP requests
func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		log.WithFields(log.Fields{
			"method": c.Request.Method,
			"path":   c.Request.URL.Path,
			"ip":     c.ClientIP(),
		}).Info("Incoming request")

		c.Next()

		log.WithFields(log.Fields{
			"method": c.Request.Method,
			"path":   c.Request.URL.Path,
			"status": c.Writer.Status(),
		}).Info("Request completed")
	}
}

// CORSMiddleware handles CORS
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
