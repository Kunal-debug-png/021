package main

import (
	"fmt"
	"os"

	log "github.com/sirupsen/logrus"
	"github.com/stocky/rewards/internal/api"
	"github.com/stocky/rewards/internal/config"
	"github.com/stocky/rewards/internal/repository"
	"github.com/stocky/rewards/internal/service"
)

func main() {
	// Setup logging
	log.SetFormatter(&log.JSONFormatter{})
	log.SetOutput(os.Stdout)
	log.SetLevel(log.InfoLevel)

	log.Info("Starting Stocky Rewards Service")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.WithError(err).Fatal("Failed to load configuration")
	}

	// Initialize repository
	repo, err := repository.New(cfg.Database.ConnectionString())
	if err != nil {
		log.WithError(err).Fatal("Failed to initialize repository")
	}
	defer repo.Close()

	// Initialize services
	priceService := service.NewPriceService(repo)
	rewardService := service.NewRewardService(repo, priceService)

	// Start price update scheduler
	priceService.StartPriceUpdateScheduler(cfg.Price.UpdateInterval)

	// Setup API router
	handler := api.NewHandler(rewardService)
	router := api.SetupRouter(handler)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.WithField("address", addr).Info("Server starting")

	if err := router.Run(addr); err != nil {
		log.WithError(err).Fatal("Failed to start server")
	}
}
