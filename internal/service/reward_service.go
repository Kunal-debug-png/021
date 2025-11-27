package service

import (
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"github.com/stocky/rewards/internal/models"
	"github.com/stocky/rewards/internal/repository"
)

type RewardService struct {
	repo         *repository.Repository
	priceService *PriceService
}

func NewRewardService(repo *repository.Repository, priceService *PriceService) *RewardService {
	return &RewardService{
		repo:         repo,
		priceService: priceService,
	}
}

// CreateReward processes a stock reward for a user
func (s *RewardService) CreateReward(req *models.RewardRequest) (*models.RewardResponse, error) {
	// Check for duplicate using idempotency key
	existing, err := s.repo.GetRewardByIdempotencyKey(req.IdempotencyKey)
	if err != nil {
		return nil, fmt.Errorf("failed to check idempotency: %w", err)
	}

	if existing != nil {
		log.WithField("idempotency_key", req.IdempotencyKey).Info("Duplicate reward request detected")
		return s.buildRewardResponse(existing)
	}

	// Ensure user exists
	if err := s.repo.CreateUserIfNotExists(req.UserID); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Get current market price
	marketPrice, err := s.priceService.GetCurrentPrice(req.StockSymbol)
	if err != nil {
		return nil, fmt.Errorf("failed to get stock price: %w", err)
	}

	// Calculate costs
	stockValue := req.Quantity * marketPrice
	fees := s.calculateFees(stockValue)
	totalCost := stockValue + fees.Brokerage + fees.STT + fees.GST

	// Create reward record
	reward := &models.StockReward{
		ID:             fmt.Sprintf("rwd_%s", uuid.New().String()[:8]),
		UserID:         req.UserID,
		StockSymbol:    req.StockSymbol,
		Quantity:       req.Quantity,
		MarketPrice:    marketPrice,
		RewardType:     req.RewardType,
		IdempotencyKey: req.IdempotencyKey,
		CreatedAt:      time.Now(),
	}

	// Start transaction
	tx, err := s.repo.BeginTx()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Save reward
	if err := s.repo.CreateStockReward(reward); err != nil {
		return nil, fmt.Errorf("failed to create reward: %w", err)
	}

	// Create ledger entries (double-entry accounting)
	now := time.Now()

	// 1. Credit stock to user
	stockCredit := &models.LedgerEntry{
		EntryType:     "STOCK_CREDIT",
		ReferenceID:   reward.ID,
		ReferenceType: "REWARD",
		UserID:        req.UserID,
		StockSymbol:   &req.StockSymbol,
		Quantity:      &req.Quantity,
		AmountINR:     &stockValue,
		Description:   fmt.Sprintf("Stock reward: %s %s", req.RewardType, req.StockSymbol),
		CreatedAt:     now,
	}
	if err := s.repo.CreateLedgerEntryTx(tx, stockCredit); err != nil {
		return nil, fmt.Errorf("failed to create stock credit entry: %w", err)
	}

	// 2. Debit cash from company
	cashDebit := &models.LedgerEntry{
		EntryType:     "CASH_DEBIT",
		ReferenceID:   reward.ID,
		ReferenceType: "REWARD",
		UserID:        req.UserID,
		AmountINR:     ptrFloat(-stockValue),
		Description:   fmt.Sprintf("Cash outflow for stock purchase: %s", req.StockSymbol),
		CreatedAt:     now,
	}
	if err := s.repo.CreateLedgerEntryTx(tx, cashDebit); err != nil {
		return nil, fmt.Errorf("failed to create cash debit entry: %w", err)
	}

	// 3. Record fees
	feeEntries := []struct {
		feeType string
		amount  float64
	}{
		{"BROKERAGE", fees.Brokerage},
		{"STT", fees.STT},
		{"GST", fees.GST},
	}

	for _, fee := range feeEntries {
		feeEntry := &models.LedgerEntry{
			EntryType:     "FEE_DEBIT",
			ReferenceID:   reward.ID,
			ReferenceType: "REWARD",
			UserID:        req.UserID,
			AmountINR:     ptrFloat(-fee.amount),
			FeeType:       &fee.feeType,
			Description:   fmt.Sprintf("%s fee for reward %s", fee.feeType, reward.ID),
			CreatedAt:     now,
		}
		if err := s.repo.CreateLedgerEntryTx(tx, feeEntry); err != nil {
			return nil, fmt.Errorf("failed to create fee entry: %w", err)
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Update average acquisition price
	if err := s.repo.UpdateAvgAcquisitionPrice(req.UserID, req.StockSymbol); err != nil {
		log.WithError(err).Warn("Failed to update avg acquisition price")
	}

	return &models.RewardResponse{
		RewardID:    reward.ID,
		UserID:      reward.UserID,
		StockSymbol: reward.StockSymbol,
		Quantity:    reward.Quantity,
		MarketPrice: marketPrice,
		TotalCost:   roundTo4Decimals(totalCost),
		Fees:        fees,
		Timestamp:   reward.CreatedAt,
	}, nil
}

// GetTodayStocks returns all stock rewards for a user today
func (s *RewardService) GetTodayStocks(userID string) (*models.TodayStocksResponse, error) {
	rewards, err := s.repo.GetTodayRewards(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get today's rewards: %w", err)
	}

	summaries := make([]models.RewardSummary, len(rewards))
	for i, r := range rewards {
		summaries[i] = models.RewardSummary{
			RewardID:    r.ID,
			StockSymbol: r.StockSymbol,
			Quantity:    r.Quantity,
			Timestamp:   r.CreatedAt,
		}
	}

	return &models.TodayStocksResponse{
		UserID:       userID,
		Date:         time.Now().Format("2006-01-02"),
		Rewards:      summaries,
		TotalRewards: len(rewards),
	}, nil
}

// GetHistoricalINR returns INR value of past rewards
func (s *RewardService) GetHistoricalINR(userID string) (*models.HistoricalINRResponse, error) {
	entriesByDate, err := s.repo.GetHistoricalRewardsByDate(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get historical rewards: %w", err)
	}

	var historicalData []models.DailyStockValue
	for date, entries := range entriesByDate {
		stockMap := make(map[string]*models.StockValueDetail)
		
		for _, entry := range entries {
			if entry.StockSymbol == nil || entry.Quantity == nil || entry.AmountINR == nil {
				continue
			}

			symbol := *entry.StockSymbol
			if _, exists := stockMap[symbol]; !exists {
				stockMap[symbol] = &models.StockValueDetail{
					Symbol:   symbol,
					Quantity: 0,
					INRValue: 0,
				}
			}

			stockMap[symbol].Quantity += *entry.Quantity
			stockMap[symbol].INRValue += *entry.AmountINR
		}

		var stocks []models.StockValueDetail
		totalValue := 0.0
		for _, detail := range stockMap {
			if detail.Quantity > 0 {
				detail.AvgPrice = roundTo4Decimals(detail.INRValue / detail.Quantity)
				detail.INRValue = roundTo4Decimals(detail.INRValue)
				stocks = append(stocks, *detail)
				totalValue += detail.INRValue
			}
		}

		if len(stocks) > 0 {
			historicalData = append(historicalData, models.DailyStockValue{
				Date:          date,
				TotalINRValue: roundTo4Decimals(totalValue),
				Stocks:        stocks,
			})
		}
	}

	return &models.HistoricalINRResponse{
		UserID:         userID,
		HistoricalData: historicalData,
	}, nil
}

// GetStats returns user statistics
func (s *RewardService) GetStats(userID string) (*models.StatsResponse, error) {
	// Get today's rewards
	todayStats, err := s.repo.GetTodayRewardStats(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get today's stats: %w", err)
	}

	// Get portfolio value
	holdings, err := s.repo.GetUserHoldings(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get holdings: %w", err)
	}

	totalValue := 0.0
	lastUpdate := time.Now()
	for _, holding := range holdings {
		price, err := s.priceService.GetCurrentPrice(holding.StockSymbol)
		if err != nil {
			log.WithError(err).WithField("symbol", holding.StockSymbol).Warn("Failed to get price")
			continue
		}
		totalValue += holding.TotalQuantity * price
	}

	return &models.StatsResponse{
		UserID:            userID,
		TodayRewards:      todayStats,
		PortfolioValueINR: roundTo4Decimals(totalValue),
		LastUpdated:       lastUpdate,
	}, nil
}

// GetPortfolio returns detailed portfolio information
func (s *RewardService) GetPortfolio(userID string) (*models.PortfolioResponse, error) {
	holdings, err := s.repo.GetUserHoldings(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get holdings: %w", err)
	}

	var details []models.HoldingDetail
	totalValue := 0.0
	lastPriceUpdate := time.Now()

	for _, holding := range holdings {
		price, err := s.priceService.GetCurrentPrice(holding.StockSymbol)
		if err != nil {
			log.WithError(err).WithField("symbol", holding.StockSymbol).Warn("Failed to get price")
			continue
		}

		currentValue := holding.TotalQuantity * price
		avgPrice := 0.0
		if holding.AvgAcquisitionPrice != nil {
			avgPrice = *holding.AvgAcquisitionPrice
		}

		details = append(details, models.HoldingDetail{
			StockSymbol:         holding.StockSymbol,
			TotalQuantity:       holding.TotalQuantity,
			CurrentPrice:        roundTo4Decimals(price),
			CurrentValueINR:     roundTo4Decimals(currentValue),
			AvgAcquisitionPrice: roundTo4Decimals(avgPrice),
		})

		totalValue += currentValue
	}

	return &models.PortfolioResponse{
		UserID:              userID,
		Holdings:            details,
		TotalPortfolioValue: roundTo4Decimals(totalValue),
		LastPriceUpdate:     lastPriceUpdate,
	}, nil
}

// Helper functions

func (s *RewardService) calculateFees(stockValue float64) models.FeeBreakdown {
	// Indian stock market fees (approximate)
	brokerage := math.Min(20.0, stockValue*0.0003) // 0.03% or ₹20, whichever is lower
	stt := stockValue * 0.00025                     // 0.025% STT on delivery
	gst := brokerage * 0.18                         // 18% GST on brokerage

	return models.FeeBreakdown{
		Brokerage: roundTo4Decimals(brokerage),
		STT:       roundTo4Decimals(stt),
		GST:       roundTo4Decimals(gst),
	}
}

func (s *RewardService) buildRewardResponse(reward *models.StockReward) (*models.RewardResponse, error) {
	stockValue := reward.Quantity * reward.MarketPrice
	fees := s.calculateFees(stockValue)
	totalCost := stockValue + fees.Brokerage + fees.STT + fees.GST

	return &models.RewardResponse{
		RewardID:    reward.ID,
		UserID:      reward.UserID,
		StockSymbol: reward.StockSymbol,
		Quantity:    reward.Quantity,
		MarketPrice: reward.MarketPrice,
		TotalCost:   roundTo4Decimals(totalCost),
		Fees:        fees,
		Timestamp:   reward.CreatedAt,
	}, nil
}

func roundTo4Decimals(value float64) float64 {
	return math.Round(value*10000) / 10000
}

func ptrFloat(value float64) *float64 {
	return &value
}
