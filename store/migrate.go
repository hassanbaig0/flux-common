package store

import (
	"context"
	"fmt"
	"os"

	"github.com/hassanbaig0/flux-common/logger"
)

// Migrate uses GORM AutoMigrate to create and evolve the shared schema.
// AutoMigrate is idempotent for the model kinds we use and keeps the Go
// definitions as the canonical source of truth.
func (s *Store) Migrate(ctx context.Context) error {
	lg := logger.New(os.Getenv("INSTANCE_ID"), os.Stdout)
	defer lg.Close()

	lg.InfoNoCtx("running common store migrations (gorm AutoMigrate)")
	if s.gormDB == nil {
		lg.Error(ctx, "gorm DB is not initialized")
		return fmt.Errorf("store: gorm DB is not initialized")
	}

	// Ensure the pgcrypto extension exists for gen_random_uuid()
	if _, err := s.pool.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS pgcrypto;`); err != nil {
		return err
	}

	if err := s.gormDB.WithContext(ctx).AutoMigrate(
		&Workflow{},
		&WorkflowEvent{},
		&Task{},
		&StepResult{},
	); err != nil {
		return err
	}

	lg.Info(ctx, "common store migrations applied successfully")
	return nil
}
