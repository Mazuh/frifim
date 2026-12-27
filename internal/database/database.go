package database

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/Mazuh/frifim/db"
	"github.com/Mazuh/frifim/internal/database/queries"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func Open(ctx context.Context, dsn string, maxConns int32) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse database configuration: %w", err)
	}
	cfg.MaxConns = maxConns
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := Check(ctx, pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database startup check: %w", err)
	}
	return pool, nil
}

func Check(ctx context.Context, pool *pgxpool.Pool) error {
	n, err := queries.New(pool).Check(ctx)
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("unexpected database check result: %d", n)
	}
	return nil
}

func Migrate(ctx context.Context, pool *pgxpool.Pool, command string) error {
	migrations, err := fs.Sub(db.Migrations, "migrations")
	if err != nil {
		return err
	}
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations)
	if err != nil {
		return err
	}
	switch command {
	case "up":
		_, err = provider.Up(ctx)
	case "down":
		_, err = provider.Down(ctx)
	case "status":
		var status []*goose.MigrationStatus
		status, err = provider.Status(ctx)
		for _, migration := range status {
			fmt.Printf("%s\t%s\t%s\n", migration.Source.Path, migration.State, migration.AppliedAt)
		}
	default:
		return fmt.Errorf("unknown migration command %q", command)
	}
	return err
}
