package mongo

import (
	"context"
	"sync"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// Client wraps MongoDB client and provides DB access (singleton-style, same as Python).
type Client struct {
	client *mongo.Client
}

var (
	instance *Client
	once     sync.Once
)

// NewClient creates and optionally connects the Mongo client.
func NewClient(ctx context.Context, uri string) (*Client, error) {
	var err error
	once.Do(func() {
		opts := options.Client().ApplyURI(uri).SetMaxPoolSize(500)
		var c *mongo.Client
		c, err = mongo.Connect(ctx, opts)
		if err != nil {
			return
		}
		instance = &Client{client: c}
	})
	if err != nil {
		return nil, err
	}
	return instance, nil
}

// Ping checks connectivity to the server.
func (c *Client) Ping(ctx context.Context) error {
	return c.client.Ping(ctx, readpref.SecondaryPreferred())
}

// DB returns a database by name.
func (c *Client) DB(name string) *mongo.Database {
	return c.client.Database(name)
}

// Close disconnects the client.
func (c *Client) Close(ctx context.Context) error {
	if instance != nil && instance.client != nil {
		return instance.client.Disconnect(ctx)
	}
	return nil
}
