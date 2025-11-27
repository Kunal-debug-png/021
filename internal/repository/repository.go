package repository

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
	"github.com/stocky/rewards/internal/models"
)

type Repository struct {
	db *sql.DB
}

func New(connectionString string) (*Repository, error) {
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Info("Database connection established")
	return &Repository{db: db}, nil
}

func (r *Repository) Close() error {
	return r.db.Close()
}

// User operations
func (r *Repository) CreateUserIfNotExists(userID string) error {
	query := `
		INSERT INTO users (id, created_at, updated_at)
		VALUES ($1, NOW(), NOW())
		ON CONFLICT (id) DO NOTHING
	`
	_, err := r.db.Exec(query, userID)
	return err
}

// Stock Reward operations
func (r *Repository) CreateStockReward(reward *models.StockReward) error {
	query := `
		INSERT INTO stock_rewards (id, user_id, stock_symbol, quantity, market_price, reward_type, idempotency_key, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.Exec(query, reward.ID, reward.UserID, reward.StockSymbol, reward.Quantity,
		reward.MarketPrice, reward.RewardType, reward.IdempotencyKey, reward.CreatedAt)
	return err
}

func (r *Repository) GetRewardByIdempotencyKey(key string) (*models.StockReward, error) {
	query := `
		SELECT id, user_id, stock_symbol, quantity, market_price, reward_type, idempotency_key, created_at
		FROM stock_rewards
		WHERE idempotency_key = $1
	`
	reward := &models.StockReward{}
	err := r.db.QueryRow(query, key).Scan(
		&reward.ID, &reward.UserID, &reward.StockSymbol, &reward.Quantity,
		&reward.MarketPrice, &reward.RewardType, &reward.IdempotencyKey, &reward.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return reward, err
}

func (r *Repository) GetTodayRewards(userID string) ([]models.StockReward, error) {
	query := `
		SELECT id, user_id, stock_symbol, quantity, market_price, reward_type, idempotency_key, created_at
		FROM stock_rewards
		WHERE user_id = $1 AND DATE(created_at) = CURRENT_DATE
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rewards []models.StockReward
	for rows.Next() {
		var reward models.StockReward
		err := rows.Scan(&reward.ID, &reward.UserID, &reward.StockSymbol, &reward.Quantity,
			&reward.MarketPrice, &reward.RewardType, &reward.IdempotencyKey, &reward.CreatedAt)
		if err != nil {
			return nil, err
		}
		rewards = append(rewards, reward)
	}
	return rewards, nil
}

// Ledger operations
func (r *Repository) CreateLedgerEntry(entry *models.LedgerEntry) error {
	query := `
		INSERT INTO ledger_entries (entry_type, reference_id, reference_type, user_id, stock_symbol, quantity, amount_inr, fee_type, description, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`
	return r.db.QueryRow(query, entry.EntryType, entry.ReferenceID, entry.ReferenceType,
		entry.UserID, entry.StockSymbol, entry.Quantity, entry.AmountINR, entry.FeeType,
		entry.Description, entry.CreatedAt).Scan(&entry.ID)
}

func (r *Repository) GetHistoricalRewardsByDate(userID string) (map[string][]models.LedgerEntry, error) {
	query := `
		SELECT id, entry_type, reference_id, reference_type, user_id, stock_symbol, quantity, amount_inr, fee_type, description, created_at
		FROM ledger_entries
		WHERE user_id = $1 
		  AND entry_type = 'STOCK_CREDIT'
		  AND DATE(created_at) < CURRENT_DATE
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string][]models.LedgerEntry)
	for rows.Next() {
		var entry models.LedgerEntry
		err := rows.Scan(&entry.ID, &entry.EntryType, &entry.ReferenceID, &entry.ReferenceType,
			&entry.UserID, &entry.StockSymbol, &entry.Quantity, &entry.AmountINR,
			&entry.FeeType, &entry.Description, &entry.CreatedAt)
		if err != nil {
			return nil, err
		}
		date := entry.CreatedAt.Format("2006-01-02")
		result[date] = append(result[date], entry)
	}
	return result, nil
}

// Stock Price operations
func (r *Repository) GetLatestStockPrice(symbol string) (*models.StockPrice, error) {
	query := `
		SELECT id, stock_symbol, price, price_date, price_time, source, created_at
		FROM stock_prices
		WHERE stock_symbol = $1
		ORDER BY price_time DESC
		LIMIT 1
	`
	price := &models.StockPrice{}
	err := r.db.QueryRow(query, symbol).Scan(
		&price.ID, &price.StockSymbol, &price.Price, &price.PriceDate,
		&price.PriceTime, &price.Source, &price.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return price, err
}

func (r *Repository) SaveStockPrice(price *models.StockPrice) error {
	query := `
		INSERT INTO stock_prices (stock_symbol, price, price_date, price_time, source, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (stock_symbol, price_date, price_time) DO UPDATE
		SET price = EXCLUDED.price
	`
	_, err := r.db.Exec(query, price.StockSymbol, price.Price, price.PriceDate,
		price.PriceTime, price.Source, price.CreatedAt)
	return err
}

// User Holdings operations
func (r *Repository) GetUserHoldings(userID string) ([]models.UserHolding, error) {
	query := `
		SELECT user_id, stock_symbol, total_quantity, avg_acquisition_price, last_updated
		FROM user_holdings
		WHERE user_id = $1 AND total_quantity > 0
		ORDER BY stock_symbol
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var holdings []models.UserHolding
	for rows.Next() {
		var holding models.UserHolding
		err := rows.Scan(&holding.UserID, &holding.StockSymbol, &holding.TotalQuantity,
			&holding.AvgAcquisitionPrice, &holding.LastUpdated)
		if err != nil {
			return nil, err
		}
		holdings = append(holdings, holding)
	}
	return holdings, nil
}

func (r *Repository) GetTodayRewardStats(userID string) (map[string]float64, error) {
	query := `
		SELECT stock_symbol, SUM(quantity) as total_quantity
		FROM stock_rewards
		WHERE user_id = $1 AND DATE(created_at) = CURRENT_DATE
		GROUP BY stock_symbol
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := make(map[string]float64)
	for rows.Next() {
		var symbol string
		var quantity float64
		if err := rows.Scan(&symbol, &quantity); err != nil {
			return nil, err
		}
		stats[symbol] = quantity
	}
	return stats, nil
}

func (r *Repository) GetAllUniqueStockSymbols() ([]string, error) {
	query := `
		SELECT DISTINCT stock_symbol
		FROM user_holdings
		WHERE total_quantity > 0
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var symbols []string
	for rows.Next() {
		var symbol string
		if err := rows.Scan(&symbol); err != nil {
			return nil, err
		}
		symbols = append(symbols, symbol)
	}
	return symbols, nil
}

// Transaction support
func (r *Repository) BeginTx() (*sql.Tx, error) {
	return r.db.Begin()
}

func (r *Repository) CreateLedgerEntryTx(tx *sql.Tx, entry *models.LedgerEntry) error {
	query := `
		INSERT INTO ledger_entries (entry_type, reference_id, reference_type, user_id, stock_symbol, quantity, amount_inr, fee_type, description, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`
	return tx.QueryRow(query, entry.EntryType, entry.ReferenceID, entry.ReferenceType,
		entry.UserID, entry.StockSymbol, entry.Quantity, entry.AmountINR, entry.FeeType,
		entry.Description, entry.CreatedAt).Scan(&entry.ID)
}

func (r *Repository) UpdateAvgAcquisitionPrice(userID, stockSymbol string) error {
	query := `
		UPDATE user_holdings
		SET avg_acquisition_price = (
			SELECT AVG(amount_inr / NULLIF(quantity, 0))
			FROM ledger_entries
			WHERE user_id = $1 
			  AND stock_symbol = $2 
			  AND entry_type = 'STOCK_CREDIT'
			  AND quantity > 0
		)
		WHERE user_id = $1 AND stock_symbol = $2
	`
	_, err := r.db.Exec(query, userID, stockSymbol)
	return err
}
