package repository

import (
	"context"
	"database/sql"
	"fmt"

	// pgx stdlib adapter registers the "pgx" driver for database/sql.
	// Goose requires a database/sql connection; pgx/stdlib bridges the two.
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// RunMigrations applies all pending goose migrations found in migrationsDir.
// It opens a separate database/sql connection (goose does not speak pgxpool)
// using the same connection string, runs migrations, then closes that connection.
// The pgxpool used by repositories is unaffected.
func RunMigrations(ctx context.Context, databaseURL string, migrationsDir string) error {
	// Open a standard database/sql connection via the pgx stdlib driver.
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("opening sql connection for migrations: %w", err)
	}
	defer func() { _ = db.Close() }()

	// Verify the connection before attempting migrations.
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("pinging database for migrations: %w", err)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("setting goose dialect: %w", err)
	}

	// goose.UpContext runs all pending migrations in order and is safe to call
	// when no migrations are pending (it is a no-op in that case).
	if err := goose.UpContext(ctx, db, migrationsDir); err != nil {
		return fmt.Errorf("running migrations: %w", err)
	}

	return nil
}
