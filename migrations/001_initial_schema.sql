CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(100) PRIMARY KEY,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS stock_rewards (
    id VARCHAR(100) PRIMARY KEY,
    user_id VARCHAR(100) NOT NULL REFERENCES users(id),
    stock_symbol VARCHAR(20) NOT NULL,
    quantity NUMERIC(18, 6) NOT NULL CHECK (quantity > 0),
    market_price NUMERIC(18, 4) NOT NULL,
    reward_type VARCHAR(50) NOT NULL,
    idempotency_key VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_rewards ON stock_rewards(user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_stock_symbol ON stock_rewards(stock_symbol);
CREATE INDEX IF NOT EXISTS idx_idempotency ON stock_rewards(idempotency_key);

CREATE TABLE IF NOT EXISTS ledger_entries (
    id BIGSERIAL PRIMARY KEY,
    entry_type VARCHAR(50) NOT NULL,
    reference_id VARCHAR(100) NOT NULL,
    reference_type VARCHAR(50) NOT NULL,
    user_id VARCHAR(100) NOT NULL REFERENCES users(id),
    stock_symbol VARCHAR(20),
    quantity NUMERIC(18, 6),
    amount_inr NUMERIC(18, 4),
    fee_type VARCHAR(50),
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_ledger ON ledger_entries(user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_reference ON ledger_entries(reference_id, reference_type);
CREATE INDEX IF NOT EXISTS idx_stock_ledger ON ledger_entries(stock_symbol, created_at);

CREATE TABLE IF NOT EXISTS stock_prices (
    id BIGSERIAL PRIMARY KEY,
    stock_symbol VARCHAR(20) NOT NULL,
    price NUMERIC(18, 4) NOT NULL,
    price_date DATE NOT NULL,
    price_time TIMESTAMP NOT NULL,
    source VARCHAR(50) DEFAULT 'MARKET_API',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE (stock_symbol, price_date, price_time)
);

CREATE INDEX IF NOT EXISTS idx_symbol_date ON stock_prices(stock_symbol, price_date DESC);

CREATE TABLE IF NOT EXISTS user_holdings (
    user_id VARCHAR(100) NOT NULL REFERENCES users(id),
    stock_symbol VARCHAR(20) NOT NULL,
    total_quantity NUMERIC(18, 6) NOT NULL DEFAULT 0,
    avg_acquisition_price NUMERIC(18, 4),
    last_updated TIMESTAMP NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, stock_symbol)
);

CREATE INDEX IF NOT EXISTS idx_user_holdings ON user_holdings(user_id);

CREATE TABLE IF NOT EXISTS stock_events (
    id BIGSERIAL PRIMARY KEY,
    stock_symbol VARCHAR(20) NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    event_date DATE NOT NULL,
    ratio_numerator NUMERIC(10, 4),
    ratio_denominator NUMERIC(10, 4),
    new_symbol VARCHAR(20),
    status VARCHAR(20) DEFAULT 'ACTIVE',
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_symbol_events ON stock_events(stock_symbol, event_date);

CREATE OR REPLACE FUNCTION update_user_holdings()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.entry_type = 'STOCK_CREDIT' OR NEW.entry_type = 'STOCK_DEBIT' THEN
        INSERT INTO user_holdings (user_id, stock_symbol, total_quantity, last_updated)
        VALUES (NEW.user_id, NEW.stock_symbol, NEW.quantity, NOW())
        ON CONFLICT (user_id, stock_symbol)
        DO UPDATE SET
            total_quantity = user_holdings.total_quantity + NEW.quantity,
            last_updated = NOW();
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_holdings
AFTER INSERT ON ledger_entries
FOR EACH ROW
EXECUTE FUNCTION update_user_holdings();

CREATE INDEX IF NOT EXISTS idx_rewards_created_date ON stock_rewards(user_id, DATE(created_at));
CREATE INDEX IF NOT EXISTS idx_ledger_created_date ON ledger_entries(user_id, DATE(created_at));
