package helper

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
)

func RollbackQuietly(ctx context.Context, tx pgx.Tx) {
	rollbackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	// tx.Rollback() always returns pgx.ErrTxClosed if the transaction has already been committed
	// or rolled back manually, which is not an error. So we need to check for that and ignore it.
	if rollbackErr := tx.Rollback(rollbackCtx); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
		slog.Error("failed to rollback transaction", "error", rollbackErr)
	}
}
