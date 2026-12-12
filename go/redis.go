package laneshift

import (
	"net"

	"github.com/redis/go-redis/v9"
)

// NewRedis builds a go-redis client from the config (REDIS_URL, else host/port).
func (c *Config) NewRedis() (*redis.Client, error) {
	if c.Redis.URL != "" {
		o, err := redis.ParseURL(c.Redis.URL)
		if err != nil {
			return nil, err
		}
		return redis.NewClient(o), nil
	}
	host, port := c.Redis.Host, c.Redis.Port
	if host == "" {
		host = "127.0.0.1"
	}
	if port == "" {
		port = "6379"
	}
	return redis.NewClient(&redis.Options{
		Addr:     net.JoinHostPort(host, port),
		Password: c.Redis.Password,
		DB:       c.Redis.DB,
	}), nil
}
