package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
	"github.com/stocky/rewards/internal/config"
)

func main() {
	log.SetFormatter(&log.TextFormatter{})
	log.SetOutput(os.Stdout)
	log.SetLevel(log.InfoLevel)

	if len(os.Args) < 2 {
		log.Fatal("Usage: go run cmd/migrate/main.go [up|down]")
	}

	command := os.Args[1]

	cfg, err := config.Load()
	if err != nil {
		log.WithError(err).Fatal("Failed to load configuration")
	}

	db, err := sql.Open("postgres", cfg.Database.ConnectionString())
	if err != nil {
		log.WithError(err).Fatal("Failed to connect to database")
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.WithError(err).Fatal("Failed to ping database")
	}

	switch command {
	case "up":
		if err := migrateUp(db); err != nil {
			log.WithError(err).Fatal("Migration failed")
		}
		log.Info("Migration completed successfully")
	case "down":
		if err := migrateDown(db); err != nil {
			log.WithError(err).Fatal("Migration rollback failed")
		}
		log.Info("Migration rollback completed")
	default:
		log.Fatalf("Unknown command: %s. Use 'up' or 'down'", command)
	}
}

func migrateUp(db *sql.DB) error {
	log.Info("Running migrations...")

	// Read migration file
	migrationPath := filepath.Join("migrations", "001_initial_schema.sql")
	content, err := os.ReadFile(migrationPath)
	if err != nil {
		return fmt.Errorf("failed to read migration file: %w", err)
	}

	// Execute migration
	if _, err := db.Exec(string(content)); err != nil {
		return fmt.Errorf("failed to execute migration: %w", err)
	}

	return nil
}

func migrateDown(db *sql.DB) error {
	log.Info("Rolling back migrations...")

	tables := []string{
		"stock_events",
		"user_holdings",
		"stock_prices",
		"ledger_entries",
		"stock_rewards",
		"users",
	}

	for _, table := range tables {
		query := fmt.Sprintf("DROP TABLE IF EXISTS %s CASCADE", table)
		if _, err := db.Exec(query); err != nil {
			return fmt.Errorf("failed to drop table %s: %w", table, err)
		}
		log.WithField("table", table).Info("Dropped table")
	}

	// Drop functions
	if _, err := db.Exec("DROP FUNCTION IF EXISTS update_user_holdings() CASCADE"); err != nil {
		return fmt.Errorf("failed to drop function: %w", err)
	}

	return nil
}
