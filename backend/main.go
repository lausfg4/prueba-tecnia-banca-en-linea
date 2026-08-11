package main

import (
	"log/slog"
	"os"

	"bank-backend/config"
	"bank-backend/routes"
)

func main() {
	// Initialize structured logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Load environment configuration
	cfg := config.LoadConfig()

	// Initialize PostgreSQL connection
	db := config.InitDB(cfg)
	defer db.Close()

	// Initialize TigerBeetle connection
	tb := config.InitTigerBeetle(cfg)
	defer tb.Close()

	// Setup Gin router with routes and middleware
	r := routes.SetupRouter(cfg, db, tb)

	// Start HTTP Server
	slog.Info("🚀 Banking backend server running", "port", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		slog.Error("❌ Server failed to start", "error", err)
		os.Exit(1)
	}
}
