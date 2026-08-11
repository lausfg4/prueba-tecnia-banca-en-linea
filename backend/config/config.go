package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port         string
	DBHost       string
	DBPort       string
	DBUser       string
	DBPassword   string
	DBName       string
	DBSSLMode            string
	DatabaseURL          string
	JWTSecret            string
	TigerBeetleClusterID string
	TigerBeetleAddress   string
	OpenRouterAPIKey     string
	FrontendURL          string
}

func LoadConfig() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbHost := os.Getenv("POSTGRES_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}

	dbPort := os.Getenv("POSTGRES_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}

	dbUser := os.Getenv("POSTGRES_USER")
	if dbUser == "" {
		dbUser = "postgres"
	}

	dbPass := os.Getenv("POSTGRES_PASSWORD")
	if dbPass == "" {
		dbPass = "postgrespassword"
	}

	dbName := os.Getenv("POSTGRES_DB")
	if dbName == "" {
		dbName = "banking_db"
	}

	dbSSL := os.Getenv("POSTGRES_SSLMODE")
	if dbSSL == "" {
		dbSSL = "disable"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "super-secret-bank-jwt-key-2026"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			dbHost, dbPort, dbUser, dbPass, dbName, dbSSL)
	}

	tbClusterID := os.Getenv("TIGERBEETLE_CLUSTER_ID")
	if tbClusterID == "" {
		tbClusterID = "0"
	}

	tbAddress := os.Getenv("TIGERBEETLE_ADDRESSES")
	if tbAddress == "" {
		tbAddress = "tigerbeetle:3000" // Default for docker-compose
	}

	return &Config{
		Port:                 port,
		DBHost:               dbHost,
		DBPort:               dbPort,
		DBUser:               dbUser,
		DBPassword:           dbPass,
		DBName:               dbName,
		DBSSLMode:            dbSSL,
		DatabaseURL:          dbURL,
		JWTSecret:            jwtSecret,
		TigerBeetleClusterID: tbClusterID,
		TigerBeetleAddress:   tbAddress,
		OpenRouterAPIKey:     os.Getenv("OPENROUTER_API_KEY"),
		FrontendURL:          os.Getenv("FRONTEND_URL"),
	}
}
