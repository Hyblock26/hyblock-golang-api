package routes

import (
	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
)

type Deps struct {
	Mongo   *mongo.Client
	Redis   *redisstore.Client
	Catalog *catalog.Loader
}
