// Package database maneja el pool de conexiones, las migraciones y las transacciones por tenant.
package database

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	"tendersecure/db"
	"tendersecure/internal/repositories"
)

// Connect abre un pool con el rol de la aplicación.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("crear pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("conectar a PostgreSQL: %w", err)
	}
	return pool, nil
}

// Migrate aplica las migraciones de goose y luego las de River, usando el rol dueño del esquema.
func Migrate(ctx context.Context, migrationURL string) error {
	pool, err := Connect(ctx, migrationURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()
	if err := migrateSchema(ctx, sqlDB); err != nil {
		return err
	}

	migrator, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		return fmt.Errorf("crear migrador de River: %w", err)
	}
	if _, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return fmt.Errorf("migrar River: %w", err)
	}
	return nil
}

func migrateSchema(ctx context.Context, sqlDB *sql.DB) error {
	goose.SetBaseFS(db.Migrations)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	if err := goose.UpContext(ctx, sqlDB, "migrations"); err != nil {
		return fmt.Errorf("migrar esquema: %w", err)
	}
	return nil
}

// WithTenantTx ejecuta fn dentro de una transacción con app.tenant_id fijado,
// de modo que las políticas RLS solo dejan ver los datos de ese tenant.
// set_config(..., true) equivale a SET LOCAL, pero acepta parámetros.
func WithTenantTx(ctx context.Context, pool *pgxpool.Pool, tenantID uuid.UUID, fn func(tx pgx.Tx, q *repositories.Queries) error) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', $1, true)", tenantID.String()); err != nil {
			return fmt.Errorf("fijar tenant: %w", err)
		}
		return fn(tx, repositories.New(tx))
	})
}
