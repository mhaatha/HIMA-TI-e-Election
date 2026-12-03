package helper

import (
	"database/sql"
	"errors"
	"log/slog"
)

func RollbackQuietly(tx *sql.Tx) {
	if rollbackErr := tx.Rollback(); rollbackErr != nil {
		if !errors.Is(rollbackErr, sql.ErrTxDone) {
			slog.Error("failed to rollback transaction", "error", rollbackErr)
		}
	}
}
