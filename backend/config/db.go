package config

import (
	"database/sql"
	"log/slog"
	"os"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB(cfg *Config) *sql.DB {
	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		slog.Error("❌ Failed to open database connection", "error", err)
		os.Exit(1)
	}

	// Connection pool settings for production-grade reliability
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Validate connection with Ping
	if err := db.Ping(); err != nil {
		slog.Warn("⚠️ Warning: Initial database ping failed. Will retry on requests.", "error", err)
	} else {
		slog.Info("✅ Connected to PostgreSQL successfully")
	}

	DB = db
	return db
}
