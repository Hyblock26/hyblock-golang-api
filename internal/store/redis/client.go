package redis

import (
	"context"
	"crypto/tls"
	"fmt"
	"strconv"
	"sync"

	"github.com/redis/go-redis/v9"
)

// Client wraps Redis client (same pool semantics as Python).
type Client struct {
	client *redis.Client
}

var (
	instance *Client
	once     sync.Once
)

// NewClient creates the Redis client with same options as Python (decode_responses=true equivalent: we use string commands).
func NewClient(host string, port int, password string) *Client {
	once.Do(func() {
		addr := host
		if port > 0 {
			addr = fmt.Sprintf("%s:%d", host, port)
		}

		var tlsConfig *tls.Config
		if password != "" {
			tlsConfig = &tls.Config{
				MinVersion: tls.VersionTLS12,
			}
		}

		opts := &redis.Options{
			Addr:      addr,
			Password:  password,
			DB:        0,
			PoolSize:  200,
			TLSConfig: tlsConfig,
		}
		instance = &Client{client: redis.NewClient(opts)}
	})
	return instance
}

// Ping checks connectivity.
func (c *Client) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

// ZRangeByScore returns members in range (same as Python redis.zrangebyscore).
func (c *Client) ZRangeByScore(ctx context.Context, key string, min, max int64) ([]string, error) {
	return c.client.ZRangeByScore(ctx, key, &redis.ZRangeBy{
		Min: strconv.FormatInt(min, 10),
		Max: strconv.FormatInt(max, 10),
	}).Result()
}

// Close closes the client.
func (c *Client) Close() error {
	if instance != nil && instance.client != nil {
		return instance.client.Close()
	}
	return nil
}
