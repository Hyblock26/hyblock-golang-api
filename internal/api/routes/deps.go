package routes

import (
	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
)

// Deps holds only shared infrastructure. Route files create their own services and handlers from these.
// This keeps the server and Deps from growing with 200+ endpoints.
type Deps struct {
	Mongo           *mongo.Client
	Redis           *redisstore.Client
	ProductsBaseURL string          // optional; for profilesTool and positionHeatmap
	Catalog         *catalog.Loader // exchange/coin catalog loaded from DB (fallback to static)
}
