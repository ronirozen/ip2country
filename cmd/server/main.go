package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/caarlos0/env/v6"
	"github.com/joho/godotenv"

	"ip2country/internal/handler"
	"ip2country/internal/middleware"
	"ip2country/internal/repository"
	"ip2country/internal/service"
)

type Config struct {
	Port   string `env:"PORT" envDefault:"8080"`
	Rps    int    `env:"RPS_LIMIT" envDefault:"10"`
	DbType string `env:"DB_TYPE" envDefault:"mock"`
}

func isRunningInDocker() bool {
	return os.Getenv("APP_ENV") == "docker"
}

func main() {
	if err := godotenv.Load(); err != nil && !isRunningInDocker() {
		slog.Info("No .env file found, relying on OS environment variables")
	}

	cfg := Config{}

	// 2. Parse environment variables into struct
	if err := env.Parse(&cfg); err != nil {
		slog.Error("unable to parse environment variables", "error", err)
		os.Exit(1)
	}

	// Dependency Injection
	repo, err := repository.NewRepository(cfg.DbType)
	if err != nil {
		slog.Error("Failed to initialize database", "error", err)
		os.Exit(1)
	}

	svc := service.NewIPService(repo)
	h := handler.NewLocationHandler(svc)

	limiter := middleware.NewLimiterMiddleware(cfg.Rps)

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/find-country", h.FindCountry)

	slog.Info("Starting server",
		"port", cfg.Port,
		"rps", cfg.Rps,
		"db_type", cfg.DbType,
	)
	if err := http.ListenAndServe(":"+cfg.Port, limiter.Handle(mux)); err != nil {
		panic(err)
	}
}
