package middleware

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// WithRLSContext executa uma query com variáveis de sessão PostgreSQL para RLS.
// userID é o UUID do pai (para queries de dashboard/config).
// deviceID é o ID do dispositivo (para queries de app_usage/telemetry).
// Pelo menos um deve ser não-vazio.
func WithRLSContext(ctx context.Context, pool *pgxpool.Pool, userID, deviceID string, fn func(ctx context.Context) error) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if userID != "" {
		_, err = tx.Exec(ctx, "SET LOCAL app.user_id = $1", userID)
		if err != nil {
			return err
		}
	}
	if deviceID != "" {
		_, err = tx.Exec(ctx, "SET LOCAL app.device_id = $1", deviceID)
		if err != nil {
			return err
		}
	}

	err = fn(ctx)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// ExecWithRLS executa uma query com variáveis RLS via pool de conexões.
func ExecWithRLS(ctx context.Context, pool *pgxpool.Pool, userID, deviceID, sql string, args ...interface{}) (pgx.Rows, error) {
	var rows pgx.Rows
	err := WithRLSContext(ctx, pool, userID, deviceID, func(ctx context.Context) error {
		var err error
		rows, err = pool.Query(ctx, sql, args...)
		return err
	})
	return rows, err
}
