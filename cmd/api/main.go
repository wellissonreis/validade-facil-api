package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"validade-facil/backend/internal/adapters/inbound/http/handlers"
	"validade-facil/backend/internal/adapters/inbound/http/middlewares"
	"validade-facil/backend/internal/adapters/inbound/http/routes"
	postgresrepo "validade-facil/backend/internal/adapters/outbound/persistence/postgres"
	"validade-facil/backend/internal/config"
	"validade-facil/backend/internal/core/services"
	"validade-facil/backend/internal/database"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load(".env")
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to open database connection", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := database.Ping(context.Background(), db); err != nil {
		logger.Error("failed to ping database", "error", err)
		os.Exit(1)
	}

	productRepository := postgresrepo.NewProductRepository(db)
	authRepository := postgresrepo.NewAuthRepository(db)
	productService := services.NewProductService(productRepository)
	authService := services.NewAuthService(authRepository, cfg.SessionTTL)
	productHandler := handlers.NewProductHandler(productService)
	authHandler := handlers.NewAuthHandler(authService)
	imageHandler := handlers.NewImageHandler(productService, cfg.UploadDir, cfg.MaxUploadBytes)
	healthHandler := handlers.NewHealthHandler(cfg)

	router := routes.NewRouter(routes.Dependencies{
		HealthHandler:  healthHandler,
		AuthHandler:    authHandler,
		ProductHandler: productHandler,
		ImageHandler:   imageHandler,
		Authenticate:   middlewares.Authentication(authService),
		UploadDir:      cfg.UploadDir,
	})

	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           middlewares.RequestLogger(logger)(middlewares.CORS(cfg.CORSAllowedOrigins)(router)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("api server started", "port", cfg.AppPort, "env", cfg.AppEnv)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("api server failed", "error", err)
			os.Exit(1)
		}
	}()

	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-shutdownCtx.Done()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logger.Info("shutting down api server")
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("api server shutdown failed", "error", err)
		os.Exit(1)
	}
}
