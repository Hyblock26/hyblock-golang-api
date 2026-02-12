package server

import (
	"context"
	"fmt"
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

	catalogLoader := catalog.NewLoader()
	if err := catalogLoader.Load(ctx, mongoClient.DB(constants.DBSettings)); err != nil {
		logger.Warn("catalog load from DB failed, using static catalog", "error", err)
	}
	catalog.SetDefaultLoader(catalogLoader)

	deps := &routes.Deps{
		Mongo:           mongoClient,
		Redis:           redisClient,
		ProductsBaseURL: cfg.ProductsBaseURL,
		Catalog:         catalogLoader,
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(logger.RequestLogger)
	r.Use(middleware.Heartbeat("/v2/ping"))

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
