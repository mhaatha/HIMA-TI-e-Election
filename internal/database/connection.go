package database

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/config"
)

func ConnectDB(cfg *config.Config) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig("")
	if err != nil {
		return nil, err
	}

	config.ConnConfig.User = cfg.PostgresUser
	config.ConnConfig.Password = cfg.PostgresPassword
	config.ConnConfig.Host = cfg.PostgresHost
	config.ConnConfig.Database = cfg.PostgresDB
	config.ConnConfig.Port = uint16(cfg.PostgresPort)

	config.MaxConns = 20
	config.MinConns = 5
	config.MaxConnIdleTime = 30 * time.Minute
	config.MaxConnLifetime = 1 * time.Hour

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, err
	}

	// Check DB connection
	err = pool.Ping(context.Background())
	if err != nil {
		return nil, err
	}

	slog.Info("connected to the database")
	return pool, nil
}
