package middleware

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// WithRLS abre uma transacao, seta app.user_id / app.device_id via set_config
// (local a transacao) e executa fn com a tx. RLS fail-closed: sem var, sem linha.
func WithRLS(ctx context.Context, pool *pgxpool.Pool, userID, deviceID string, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if userID != "" {
		if _, err := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", userID); err != nil {
			return err
		}
	}
	if deviceID != "" {
		if _, err := tx.Exec(ctx, "SELECT set_config('app.device_id', $1, true)", deviceID); err != nil {
			return err
		}
	}

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
