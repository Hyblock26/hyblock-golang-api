package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"bitbucket.org/hyblock/go-api/internal/api/routes"
	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/internal/config"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/logger"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// Server holds HTTP server and stores.
type Server struct {
	cfg    *config.Config
	server *http.Server
	mongo  *mongo.Client
	redis  *redisstore.Client
}

// New builds the server: creates stores only, then mounts routes. Route files create their own services/handlers from Deps.
func New(ctx context.Context, cfg *config.Config) (*Server, error) {
	mongoClient, err := mongo.NewClient(ctx, cfg.MongoURI)
	if err != nil {
		return nil, fmt.Errorf("mongo: %w", err)
	}
	redisClient := redisstore.NewClient(cfg.RedisHost, cfg.RedisPort, cfg.RedisPass)

	// Verify connections before proceeding
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := mongoClient.Ping(pingCtx); err != nil {
		return nil, fmt.Errorf("mongo ping: %w", err)
	}
	logger.Info("mongo connection OK")
	if err := redisClient.Ping(pingCtx); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}
	logger.Info("redis connection OK")

	catalogLoader := catalog.NewLoader()
	if err := catalogLoader.Load(ctx, mongoClient.DB(constants.DBSettings)); err != nil {
		logger.Warn("catalog load from DB failed", "error", err)
	}
	catalog.SetDefaultLoader(catalogLoader)

	// Liquidation heatmap loader (remote config)
	liquidationHeatmapLoader := catalog.NewLiquidationHeatmapLoader()
	if err := liquidationHeatmapLoader.Load(ctx); err != nil {
		logger.Warn("liquidation heatmap catalog load failed", "error", err)
	}
	catalog.SetDefaultLiquidationHeatmapLoader(liquidationHeatmapLoader)

	// Leaderboard loader
	leaderboardLoader := catalog.NewLeaderboardLoader()
	err = leaderboardLoader.Load(ctx, mongoClient.DB(constants.DBAnalytics))
	if err != nil {
		log.Fatal(err)
	}
	catalog.SetDefaultLeaderboardLoader(leaderboardLoader)

	deps := &routes.Deps{
		Mongo:   mongoClient,
		Redis:   redisClient,
		Catalog: catalogLoader,
	}

	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-API-Key", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false, // must be false when AllowedOrigins is "*"
		MaxAge:           300,
	}))
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(logger.RequestLogger)
	r.Use(middleware.Heartbeat("/professional-api/v2/ping"))

	routes.Mount(r, deps)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.ServerPort),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	return &Server{
		cfg:    cfg,
		server: srv,
		mongo:  mongoClient,
		redis:  redisClient,
	}, nil
}

// Start starts the HTTP server (blocking).
func (s *Server) Start() error {
	return s.server.ListenAndServe()
}

// Shutdown gracefully shuts down the server and closes stores.
func (s *Server) Shutdown(ctx context.Context) error {
	_ = s.server.Shutdown(ctx)
	_ = s.mongo.Close(ctx)
	_ = s.redis.Close()
	return nil
}
