// Package database owns the PostgreSQL connection pool and the transaction
// helper that feature repositories build on. Generated query code lives in
// the db subpackage; nothing here contains business logic.
package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Madoha/gulder.kz/backend/internal/common/config"
)

// NewPool opens and verifies the connection pool.
//
// It pings before returning: a process that cannot reach its database should
// fail at startup, where an orchestrator will notice and hold the rollout,
// rather than serving errors on the first request.
func NewPool(ctx context.Context, cfg config.Database, log *slog.Logger) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}

	poolCfg.MaxConns = cfg.MaxConns
	poolCfg.MinConns = cfg.MinConns

	// Recycling connections bounds the damage from a server-side leak and
	// lets a rolling Postgres upgrade drain old backends.
	poolCfg.MaxConnLifetime = cfg.MaxConnLifetime
	poolCfg.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolCfg.ConnConfig.ConnectTimeout = cfg.ConnectTimeout

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create connection pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	log.Info("database connected",
		slog.Int("max_conns", int(cfg.MaxConns)),
		slog.Int("min_conns", int(cfg.MinConns)),
	)

	return pool, nil
}

// Health reports whether the database is reachable, for the /ready probe.
// It uses its own short timeout so a hung database turns into a fast
// "not ready" instead of a probe that blocks until the request times out.
func Health(ctx context.Context, pool *pgxpool.Pool) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return pool.Ping(ctx)
}
