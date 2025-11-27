# Stocky - Stock Rewards System

A REST API service for managing stock rewards built with Go, Gin, and PostgreSQL.

## How It Works

The system allows users to earn shares of Indian stocks as rewards. When a user receives a reward, the system records the transaction in a double-entry ledger that tracks both the stock units given to the user and the costs incurred by the company including brokerage fees, securities transaction tax, and GST.

Stock prices are updated every hour to maintain current portfolio valuations. The system prevents duplicate rewards using idempotency keys and maintains a complete audit trail of all transactions.

## Technology Stack

- Go 1.21
- Gin Web Framework
- PostgreSQL 14
- Logrus

## Setup

Install dependencies:
```bash
go mod download
```

Create database:
```bash
createdb assignment
```

Configure environment by copying .env.example to .env and updating database credentials.

Run migrations:
```bash
go run cmd/migrate/main.go up
```

Start server:
```bash
go run cmd/server/main.go
```

Server runs on http://localhost:8080

## API Endpoints

POST /reward - Create a stock reward for a user
GET /today-stocks/:userId - Get all rewards for today
GET /historical-inr/:userId - Get INR value of past rewards
GET /stats/:userId - Get user statistics and portfolio value
GET /portfolio/:userId - Get detailed portfolio holdings
GET /health - Health check

## Database

The database named assignment contains six tables. The users table stores user information. The stock_rewards table records each reward event with quantity and price. The ledger_entries table implements double-entry accounting with entries for stock credits, cash debits, and fee debits. The stock_prices table maintains historical price data. The user_holdings table aggregates user positions. The stock_events table tracks corporate actions like splits and mergers.

A database trigger automatically updates user holdings whenever a new ledger entry is created.

## Testing

Import the Postman collection from postman/Stocky_API.postman_collection.json to test all endpoints.

## Project Structure

cmd/server contains the main application entry point
cmd/migrate contains the database migration tool
internal/api contains HTTP handlers and routing
internal/config contains configuration management
internal/models contains data structures
internal/repository contains database operations
internal/service contains business logic
migrations contains SQL schema files

## Fee Calculation

Fees are calculated based on Indian stock market regulations. Brokerage is 0.03% of transaction value with a maximum of 20 rupees. Securities transaction tax is 0.025% of transaction value. GST is 18% of brokerage.

## Edge Cases

The system handles duplicate requests using unique idempotency keys. Stock splits and mergers are tracked in the stock_events table. Rounding errors are prevented using NUMERIC data types with precise decimal places. Price API failures are handled with caching and fallback to last known prices. Adjustments and refunds are recorded as reversal entries in the ledger.
