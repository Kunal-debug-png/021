package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"github.com/stocky/rewards/internal/models"
	"github.com/stocky/rewards/internal/service"
)

type Handler struct {
	rewardService *service.RewardService
}

func NewHandler(rewardService *service.RewardService) *Handler {
	return &Handler{
		rewardService: rewardService,
	}
}

// CreateReward handles POST /reward
func (h *Handler) CreateReward(c *gin.Context) {
	var req models.RewardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.WithError(err).Error("Invalid request payload")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload", "details": err.Error()})
		return
	}

	log.WithFields(log.Fields{
		"user_id":      req.UserID,
		"stock_symbol": req.StockSymbol,
		"quantity":     req.Quantity,
	}).Info("Processing reward request")

	response, err := h.rewardService.CreateReward(&req)
	if err != nil {
		log.WithError(err).Error("Failed to create reward")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create reward", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// GetTodayStocks handles GET /today-stocks/:userId
func (h *Handler) GetTodayStocks(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	log.WithField("user_id", userID).Info("Fetching today's stocks")

	response, err := h.rewardService.GetTodayStocks(userID)
	if err != nil {
		log.WithError(err).Error("Failed to get today's stocks")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get today's stocks", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetHistoricalINR handles GET /historical-inr/:userId
func (h *Handler) GetHistoricalINR(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	log.WithField("user_id", userID).Info("Fetching historical INR values")

	response, err := h.rewardService.GetHistoricalINR(userID)
	if err != nil {
		log.WithError(err).Error("Failed to get historical INR")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get historical INR", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetStats handles GET /stats/:userId
func (h *Handler) GetStats(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	log.WithField("user_id", userID).Info("Fetching user stats")

	response, err := h.rewardService.GetStats(userID)
	if err != nil {
		log.WithError(err).Error("Failed to get stats")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stats", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetPortfolio handles GET /portfolio/:userId
func (h *Handler) GetPortfolio(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	log.WithField("user_id", userID).Info("Fetching user portfolio")

	response, err := h.rewardService.GetPortfolio(userID)
	if err != nil {
		log.WithError(err).Error("Failed to get portfolio")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get portfolio", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// HealthCheck handles GET /health
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"service": "stocky-rewards",
	})
}
