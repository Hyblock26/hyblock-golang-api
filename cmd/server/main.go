package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bitbucket.org/hyblock/go-api/internal/config"
	"bitbucket.org/hyblock/go-api/internal/server"
	"bitbucket.org/hyblock/go-api/pkg/logger"

	_ "bitbucket.org/hyblock/go-api/docs"
)

// @title           Hyblock Go API
// @version         1.0
// @description     API for Hyblock data services (funding rate, orderbook, orderflow, longs/shorts, open interest, and more).
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    https://www.hyblock.com
// @contact.email  support@hyblock.com

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      products.dev.hyblockcapital.com
// @BasePath  /professional-api

// @securityDefinitions.oauth2.password OAuth2Password
// @tokenUrl https://example.com/oauth/token
// @description OAuth2 password flow. Use the returned access token as Bearer in the Authorization header.
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key

// @Security OAuth2Password
// @Security ApiKeyAuth

// @externalDocs.description  OpenAPI
// @externalDocs.url          https://swagger.io/resources/open-api/

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Default().Error("config load failed", "error", err)
		os.Exit(1)
	}
	logger.Init(cfg)
	if cfg.MongoURI == "" {
		logger.Error("MONGO_URI is required")
		os.Exit(1)
	}

	ctx := context.Background()
	srv, err := server.New(ctx, cfg)
	if err != nil {
		logger.Error("server init failed", "error", err)
		os.Exit(1)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.Info("server listening", "port", cfg.ServerPort)
		if err := srv.Start(); err != nil && err != context.Canceled {
			logger.Error("server stopped", "error", err)
		}
	}()

	<-quit
	logger.Info("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown error", "error", err)
	}
	logger.Info("done")
}
