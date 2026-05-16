package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Store is the Postgres client wrapper shared across services. It exposes both
// a pgx connection pool for low-level queries and a GORM DB for migrations and
// convenience.
type Store struct {
	pool   *pgxpool.Pool
	gormDB *gorm.DB
}

// New creates a new Store and verifies the connection for both pgx and GORM.
func New(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("store: failed to connect (pgx): %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("store: failed to ping (pgx): %w", err)
	}

	// Initialize GORM using the same DSN. GORM opens its own underlying sql.DB.
	gdb, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("store: failed to open gorm: %w", err)
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("store: failed to get gorm sql DB: %w", err)
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		sqlDB.Close()
		pool.Close()
		return nil, fmt.Errorf("store: failed to ping gorm sql DB: %w", err)
	}

	return &Store{pool: pool, gormDB: gdb}, nil
}

// Close closes the underlying connections.
func (s *Store) Close() {
	if s.gormDB != nil {
		if sqlDB, err := s.gormDB.DB(); err == nil && sqlDB != nil {
			sqlDB.Close()
		}
	}
	if s.pool != nil {
		s.pool.Close()
	}
}

// Pool exposes the underlying pgx pool for raw queries when needed.
func (s *Store) Pool() *pgxpool.Pool {
	return s.pool
}

// Gorm returns the GORM DB instance for migrations and high-level operations.
func (s *Store) Gorm() *gorm.DB {
	return s.gormDB
}
