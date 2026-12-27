package database

import (
	"context"
	"crypto/tls"
	"log/slog"
	"net"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"bimbelin/internal/platform/config"
)

const redisConnectTimeout = 3 * time.Second

func NewRedis(ctx context.Context, cfg config.Redis) *redis.Client {
	if cfg.Host == "" {
		slog.Info("REDIS_HOST kosong, rate limit memakai memori")
		return nil
	}

	opt := &redis.Options{
		Addr:                  net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Password:              cfg.Password,
		MaxRetries:            -1,
		DialTimeout:           redisConnectTimeout,
		ContextTimeoutEnabled: true,
		MinIdleConns:          2,
	}
	if cfg.TLS {
		opt.TLSConfig = &tls.Config{ServerName: cfg.Host, MinVersion: tls.VersionTLS12}
	}

	client := redis.NewClient(opt)

	pingCtx, cancel := context.WithTimeout(ctx, redisConnectTimeout)
	defer cancel()
	if err := client.Ping(pingCtx).Err(); err != nil {
		slog.Warn("redis belum bisa dihubungi, server tetap jalan", "error", err)
	}
	return client
}
