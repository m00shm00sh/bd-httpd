package main

import (
	"database/sql"
	"dev.null/m00shm00sh/httpd/internal/database"
	"errors"
	"fmt"
	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

type startupConfig struct {
	dbURL           string
	isDev           bool
	jwtIssuer       string
	jwtSecret       []byte
	polka           string
	rateLimitMax    int
	rateLimitWindow time.Duration
}

func loadStartupConfig() (startupConfig, error) {
	_ = godotenv.Load()
	cfg := startupConfig{
		dbURL:        os.Getenv("DB_URL"),
		isDev:        os.Getenv("PLATFORM") == "dev",
		jwtIssuer:    os.Getenv("JWT_ISSUER"),
		polka:        os.Getenv("POLKA_KEY"),
		rateLimitMax: envPositiveInt("RATE_LIMIT_MAX_REQUESTS", defaultRateLimitMaxRequests),
		rateLimitWindow: time.Duration(envPositiveInt(
			"RATE_LIMIT_WINDOW_SECS", defaultRateLimitWindowSecs,
		)) * time.Second,
	}
	jwtSecretStr := os.Getenv("JWT_SECRET")
	if strings.Contains(cfg.polka, "insert your own") || strings.TrimSpace(cfg.polka) == "" {
		return cfg, errors.New("unset POLKA_KEY")
	}
	if strings.Contains(jwtSecretStr, "insert your own") ||
		strings.TrimSpace(jwtSecretStr) == "" || len(jwtSecretStr) < 32 {
		return cfg, errors.New("JWT_SECRET must be at least 32 bytes")
	}
	if cfg.jwtIssuer == "" {
		cfg.jwtIssuer = "chirpy"
	}
	cfg.jwtSecret = []byte(jwtSecretStr)
	return cfg, nil
}

func main() {
	cfg, err := loadStartupConfig()
	if err != nil {
		slog.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	dbConn, err := sql.Open("sqlite3", sqliteDSN(cfg.dbURL))
	if err != nil {
		slog.Error("open database", "error", err)
		os.Exit(1)
	}
	defer dbConn.Close()
	dbQueries := database.New(dbConn)

	ac := apiConf{
		hits:            atomic.Int32{},
		db:              dbQueries,
		isDev:           cfg.isDev,
		logger:          slog.Default(),
		polka:           cfg.polka,
		jwtIssuer:       cfg.jwtIssuer,
		jwtSecret:       cfg.jwtSecret,
		passwordEncoder: bcryptEncoder{},
		rateLimiter: newTokenBucketRateLimiter(
			cfg.rateLimitMax,
			cfg.rateLimitWindow,
		),
	}

	mux, err := ac.configureRoutes()
	if err != nil {
		slog.Error("configure routes", "error", err)
		os.Exit(1)
	}
	s := http.Server{
		Handler:           mux,
		Addr:              ":8080",
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	if err := s.ListenAndServe(); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
	}
}

func sqliteDSN(dbURL string) string {
	if strings.Contains(dbURL, "_foreign_keys=") || strings.Contains(dbURL, "_fk=") {
		return dbURL
	}
	sep := "?"
	if strings.Contains(dbURL, "?") {
		sep = "&"
	}
	return dbURL + sep + "_foreign_keys=on"
}
