package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	_ "github.com/lib/pq"

	httpadapter "github.com/grupo-mariposa/service-b/internal/adapters/inbound/http"
	bookhttp "github.com/grupo-mariposa/service-b/internal/adapters/outbound/http"
	"github.com/grupo-mariposa/service-b/internal/adapters/outbound/persistence"
	"github.com/grupo-mariposa/service-b/internal/application"
)

func main() {
	cfg := loadConfig()

	db, err := connectDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := runMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	httpClient := &http.Client{Timeout: 5 * time.Second}

	loanRepo := persistence.NewPostgresLoanRepository(db)
	bookValidator := bookhttp.NewBookHTTPValidator(cfg.ServiceAURL, httpClient)
	authValidator := bookhttp.NewAuthHTTPValidator(cfg.ServiceAURL, httpClient)

	loanUseCase := application.NewLoanUseCase(loanRepo, bookValidator)
	loanHandler := httpadapter.NewLoanHandler(loanUseCase)

	r := chi.NewRouter()
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.Timeout(30 * time.Second))

	r.Route("/api/loans", func(r chi.Router) {
		r.Use(httpadapter.AuthMiddleware(authValidator))
		r.Post("/", loanHandler.RegisterLoan)
		r.Post("/{id}/return", loanHandler.ReturnLoan)
		r.Get("/active", loanHandler.ListActiveLoans)
		r.Get("/history", loanHandler.ListLoanHistory)
	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.ServerPort),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Service B listening on port %s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}

type Config struct {
	ServerPort  string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	ServiceAURL string
	LogLevel    string
}

func loadConfig() Config {
	return Config{
		ServerPort:  getEnv("SERVER_PORT", "8081"),
		DBHost:      getEnv("DB_B_HOST", "localhost"),
		DBPort:      getEnv("DB_B_PORT", "5432"),
		DBUser:      getEnv("DB_B_USER", ""),
		DBPassword:  getEnv("DB_B_PASSWORD", ""),
		DBName:      getEnv("DB_B_NAME", ""),
		ServiceAURL: getEnv("SERVICE_A_URL", "http://localhost:8080"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func requireEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("missing required env: %s", key)
	}
	return val
}

func connectDB(cfg Config) (*sql.DB, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}

func runMigrations(db *sql.DB) error {
	migrations := []string{
		`CREATE EXTENSION IF NOT EXISTS "pgcrypto"`,
		`CREATE TABLE IF NOT EXISTS loans (
			id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id     UUID NOT NULL,
			book_id     UUID NOT NULL,
			status      VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
			borrowed_at TIMESTAMP NOT NULL DEFAULT NOW(),
			returned_at TIMESTAMP,
			created_at  TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_loans_user_id ON loans(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_loans_status ON loans(status)`,
	}

	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}
	return nil
}
