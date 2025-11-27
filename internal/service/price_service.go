package service

import (
	"math/rand"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/stocky/rewards/internal/models"
	"github.com/stocky/rewards/internal/repository"
)

type PriceService struct {
	repo *repository.Repository
}

func NewPriceService(repo *repository.Repository) *PriceService {
	return &PriceService{repo: repo}
}

// GetCurrentPrice fetches the latest price for a stock symbol
// In production, this would call an external API
func (s *PriceService) GetCurrentPrice(symbol string) (float64, error) {
	// Check if we have a recent price (within last 2 hours)
	price, err := s.repo.GetLatestStockPrice(symbol)
	if err != nil {
		log.WithError(err).Error("Failed to get latest stock price")
	}

	if price != nil && time.Since(price.PriceTime) < 2*time.Hour {
		return price.Price, nil
	}

	// Generate a new price (simulated market API)
	newPrice := s.generateMockPrice(symbol)
	
	// Save the new price
	priceModel := &models.StockPrice{
		StockSymbol: symbol,
		Price:       newPrice,
		PriceDate:   time.Now(),
		PriceTime:   time.Now(),
		Source:      "MOCK_API",
		CreatedAt:   time.Now(),
	}

	if err := s.repo.SaveStockPrice(priceModel); err != nil {
		log.WithError(err).Warn("Failed to save stock price")
	}

	return newPrice, nil
}

// generateMockPrice simulates fetching price from market API
// Returns random prices for demonstration
func (s *PriceService) generateMockPrice(symbol string) float64 {
	// Base prices for common Indian stocks
	basePrices := map[string]float64{
		"RELIANCE": 2450.00,
		"TCS":      3500.00,
		"INFY":     1450.00,
		"HDFCBANK": 1650.00,
		"ICICIBANK": 950.00,
		"SBIN":      600.00,
		"BHARTIARTL": 850.00,
		"ITC":       420.00,
		"WIPRO":     450.00,
		"LT":        3200.00,
	}

	basePrice, exists := basePrices[symbol]
	if !exists {
		basePrice = 1000.00 // Default for unknown stocks
	}

	// Add random variation of ±5%
	variation := (rand.Float64() - 0.5) * 0.1 // -5% to +5%
	return basePrice * (1 + variation)
}

// UpdateAllPrices updates prices for all stocks in the system
func (s *PriceService) UpdateAllPrices() error {
	symbols, err := s.repo.GetAllUniqueStockSymbols()
	if err != nil {
		return err
	}

	log.WithField("count", len(symbols)).Info("Updating stock prices")

	for _, symbol := range symbols {
		price := s.generateMockPrice(symbol)
		priceModel := &models.StockPrice{
			StockSymbol: symbol,
			Price:       price,
			PriceDate:   time.Now(),
			PriceTime:   time.Now(),
			Source:      "SCHEDULED_UPDATE",
			CreatedAt:   time.Now(),
		}

		if err := s.repo.SaveStockPrice(priceModel); err != nil {
			log.WithError(err).WithField("symbol", symbol).Error("Failed to update price")
		}
	}

	return nil
}

// StartPriceUpdateScheduler starts a background job to update prices periodically
func (s *PriceService) StartPriceUpdateScheduler(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			if err := s.UpdateAllPrices(); err != nil {
				log.WithError(err).Error("Failed to update prices")
			}
		}
	}()
	log.WithField("interval", interval).Info("Price update scheduler started")
}
