package main

import (
	"database/sql"
	"dev.null/m00shm00sh/httpd/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

func main() {
	godotenv.Load()
	dbUrl := os.Getenv("DB_URL")
	isDev := os.Getenv("PLATFORM") == "dev"
	jwtSecretStr := os.Getenv("JWT_SECRET")
	jwtIssuer := os.Getenv("JWT_ISSUER")
	polka := os.Getenv("POLKA_KEY")

	if strings.Contains(polka, "insert your own") || strings.TrimSpace(polka) == "" {
		panic("unset POLKA_KEY")
	}
	if strings.Contains(jwtSecretStr, "insert your own") {
		panic("unset JWT_SECRET")
	}
	if strings.TrimSpace(jwtSecretStr) == "" || len(jwtSecretStr) < 32 {
		panic("JWT_SECRET must be at least 32 bytes")
	}
	if jwtIssuer == "" {
		jwtIssuer = "chirpy"
	}
	jwtSecret := []byte(jwtSecretStr)

	dbConn, err := sql.Open("sqlite3", sqliteDSN(dbUrl))
	if err != nil {
		panic(err)
	}
	dbQueries := database.New(dbConn)

	rateLimitMax := envPositiveInt("RATE_LIMIT_MAX_REQUESTS", defaultRateLimitMaxRequests)
	rateLimitWindowSecs := envPositiveInt("RATE_LIMIT_WINDOW_SECS", defaultRateLimitWindowSecs)

	ac := apiConf{
		hits:            atomic.Int32{},
		db:              dbQueries,
		isDev:           isDev,
		logger:          slog.Default(),
		polka:           polka,
		jwtIssuer:       jwtIssuer,
		jwtSecret:       jwtSecret,
		passwordEncoder: bcryptEncoder{},
		rateLimiter: newTokenBucketRateLimiter(
			rateLimitMax,
			time.Duration(rateLimitWindowSecs)*time.Second,
		),
	}

	mux := ac.configureRoutes()
	s := http.Server{Handler: mux, Addr: ":8080"}
	s.ListenAndServe()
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
