package models

import (
	"time"
)

type User struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type StockReward struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	StockSymbol     string    `json:"stock_symbol"`
	Quantity        float64   `json:"quantity"`
	MarketPrice     float64   `json:"market_price"`
	RewardType      string    `json:"reward_type"`
	IdempotencyKey  string    `json:"idempotency_key"`
	CreatedAt       time.Time `json:"created_at"`
}

type LedgerEntry struct {
	ID            int64     `json:"id"`
	EntryType     string    `json:"entry_type"`
	ReferenceID   string    `json:"reference_id"`
	ReferenceType string    `json:"reference_type"`
	UserID        string    `json:"user_id"`
	StockSymbol   *string   `json:"stock_symbol,omitempty"`
	Quantity      *float64  `json:"quantity,omitempty"`
	AmountINR     *float64  `json:"amount_inr,omitempty"`
	FeeType       *string   `json:"fee_type,omitempty"`
	Description   string    `json:"description"`
	CreatedAt     time.Time `json:"created_at"`
}

type StockPrice struct {
	ID          int64     `json:"id"`
	StockSymbol string    `json:"stock_symbol"`
	Price       float64   `json:"price"`
	PriceDate   time.Time `json:"price_date"`
	PriceTime   time.Time `json:"price_time"`
	Source      string    `json:"source"`
	CreatedAt   time.Time `json:"created_at"`
}

type UserHolding struct {
	UserID               string    `json:"user_id"`
	StockSymbol          string    `json:"stock_symbol"`
	TotalQuantity        float64   `json:"total_quantity"`
	AvgAcquisitionPrice  *float64  `json:"avg_acquisition_price,omitempty"`
	LastUpdated          time.Time `json:"last_updated"`
}

type StockEvent struct {
	ID               int64     `json:"id"`
	StockSymbol      string    `json:"stock_symbol"`
	EventType        string    `json:"event_type"`
	EventDate        time.Time `json:"event_date"`
	RatioNumerator   *float64  `json:"ratio_numerator,omitempty"`
	RatioDenominator *float64  `json:"ratio_denominator,omitempty"`
	NewSymbol        *string   `json:"new_symbol,omitempty"`
	Status           string    `json:"status"`
	Description      string    `json:"description"`
	CreatedAt        time.Time `json:"created_at"`
}

// Request/Response DTOs

type RewardRequest struct {
	UserID         string  `json:"user_id" binding:"required"`
	StockSymbol    string  `json:"stock_symbol" binding:"required"`
	Quantity       float64 `json:"quantity" binding:"required,gt=0"`
	RewardType     string  `json:"reward_type" binding:"required"`
	IdempotencyKey string  `json:"idempotency_key" binding:"required"`
}

type RewardResponse struct {
	RewardID    string             `json:"reward_id"`
	UserID      string             `json:"user_id"`
	StockSymbol string             `json:"stock_symbol"`
	Quantity    float64            `json:"quantity"`
	MarketPrice float64            `json:"market_price"`
	TotalCost   float64            `json:"total_cost"`
	Fees        FeeBreakdown       `json:"fees"`
	Timestamp   time.Time          `json:"timestamp"`
}

type FeeBreakdown struct {
	Brokerage float64 `json:"brokerage"`
	STT       float64 `json:"stt"`
	GST       float64 `json:"gst"`
}

type TodayStocksResponse struct {
	UserID       string                `json:"user_id"`
	Date         string                `json:"date"`
	Rewards      []RewardSummary       `json:"rewards"`
	TotalRewards int                   `json:"total_rewards"`
}

type RewardSummary struct {
	RewardID    string    `json:"reward_id"`
	StockSymbol string    `json:"stock_symbol"`
	Quantity    float64   `json:"quantity"`
	Timestamp   time.Time `json:"timestamp"`
}

type HistoricalINRResponse struct {
	UserID         string                `json:"user_id"`
	HistoricalData []DailyStockValue     `json:"historical_data"`
}

type DailyStockValue struct {
	Date          string              `json:"date"`
	TotalINRValue float64             `json:"total_inr_value"`
	Stocks        []StockValueDetail  `json:"stocks"`
}

type StockValueDetail struct {
	Symbol    string  `json:"symbol"`
	Quantity  float64 `json:"quantity"`
	AvgPrice  float64 `json:"avg_price"`
	INRValue  float64 `json:"inr_value"`
}

type StatsResponse struct {
	UserID            string             `json:"user_id"`
	TodayRewards      map[string]float64 `json:"today_rewards"`
	PortfolioValueINR float64            `json:"portfolio_value_inr"`
	LastUpdated       time.Time          `json:"last_updated"`
}

type PortfolioResponse struct {
	UserID               string              `json:"user_id"`
	Holdings             []HoldingDetail     `json:"holdings"`
	TotalPortfolioValue  float64             `json:"total_portfolio_value"`
	LastPriceUpdate      time.Time           `json:"last_price_update"`
}

type HoldingDetail struct {
	StockSymbol          string  `json:"stock_symbol"`
	TotalQuantity        float64 `json:"total_quantity"`
	CurrentPrice         float64 `json:"current_price"`
	CurrentValueINR      float64 `json:"current_value_inr"`
	AvgAcquisitionPrice  float64 `json:"avg_acquisition_price"`
}
