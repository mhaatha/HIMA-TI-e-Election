package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	apperrors "github.com/mhaatha/HIMA-TI-e-Election/internal/errors"
)

type Config struct {
	AppEnv     string
	ServerPort int

	LogLevel string

	PostgresDB       string
	PostgresUser     string
	PostgresPassword string
	PostgresHost     string
	PostgresPort     int

	S3AccessKeyId     string
	S3SecretAccessKey string
	S3Bucket          string
	S3URL             string

	FrontendURL string
}

func NewConfig() (*Config, error) {
	// Godotenv is only executed when APP_ENV != production
	// If APP_ENV == production, environment will be received from the OS environment
	if os.Getenv("APP_ENV") != "production" {
		if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}

	appEnv, err := getEnvString("APP_ENV", "development")
	if err != nil {
		return nil, fmt.Errorf("failed to get APP_ENV: %w", err)
	}

	serverPort, err := getEnvInt("SERVER_PORT", 8080)
	if err != nil {
		return nil, fmt.Errorf("failed to get SERVER_PORT: %w", err)
	}

	logLevel, err := getEnvString("LOG_LEVEL", "")
	if err != nil {
		return nil, fmt.Errorf("failed to get LOG_LEVEL: %w", err)
	}

	postgresDB, err := getEnvString("POSTGRES_DB", "")
	if err != nil {
		return nil, fmt.Errorf("failed to get POSTGRES_DB: %w", err)
	}

	postgresUser, err := getEnvString("POSTGRES_USER", "")
	if err != nil {
		return nil, fmt.Errorf("failed to get POSTGRES_USER: %w", err)
	}

	postgresPassword, err := getEnvString("POSTGRES_PASSWORD", "")
	if err != nil {
		return nil, fmt.Errorf("failed to get POSTGRES_PASSWORD: %w", err)
	}

	postgresHost, err := getEnvString("POSTGRES_HOST", "localhost")
	if err != nil {
		return nil, fmt.Errorf("failed to get POSTGRES_HOST: %w", err)
	}

	postgresPort, err := getEnvInt("POSTGRES_PORT", 5432)
	if err != nil {
		return nil, fmt.Errorf("failed to get POSTGRES_PORT: %w", err)
	}

	s3AccessKeyId, err := getEnvString("S3_ACCESS_KEY_ID", "")
	if err != nil {
		return nil, fmt.Errorf("failed to get S3_ACCESS_KEY_ID: %w", err)
	}

	s3SecretAccessKey, err := getEnvString("S3_SECRET_ACCESS_KEY", "")
	if err != nil {
		return nil, fmt.Errorf("failed to get S3_SECRET_ACCESS_KEY: %w", err)
	}

	s3Bucket, err := getEnvString("S3_BUCKET", "default-bucket")
	if err != nil {
		return nil, fmt.Errorf("failed to get S3_BUCKET: %w", err)
	}

	s3URL, err := getEnvString("S3_URL", "")
	if err != nil {
		return nil, fmt.Errorf("failed to get S3_URL: %w", err)
	}

	frontendURL, err := getEnvString("FRONTEND_URL", "*")
	if err != nil {
		return nil, fmt.Errorf("failed to get FRONTEND_URL: %w", err)
	}

	return &Config{
		AppEnv:            appEnv,
		ServerPort:        serverPort,
		LogLevel:          logLevel,
		PostgresDB:        postgresDB,
		PostgresUser:      postgresUser,
		PostgresPassword:  postgresPassword,
		PostgresHost:      postgresHost,
		PostgresPort:      postgresPort,
		S3AccessKeyId:     s3AccessKeyId,
		S3SecretAccessKey: s3SecretAccessKey,
		S3Bucket:          s3Bucket,
		S3URL:             s3URL,
		FrontendURL:       frontendURL,
	}, nil
}

// getEnvString returns the value of the key if it exists, but will return
// the value of the fallback if it doesn't exist
func getEnvString(key, fallback string) (string, error) {
	if value, exists := os.LookupEnv(key); exists {
		if key == "POSTGRES_DB" || key == "POSTGRES_USER" || key == "POSTGRES_PASSWORD" || key == "S3_ACCESS_KEY_ID" || key == "S3_SECRET_ACCESS_KEY" || key == "S3_URL" {
			if value == "" {
				return "", fmt.Errorf("%w: '%v' can not be empty", apperrors.ErrEnvRequired, key)
			}
		}

		if key == "LOG_LEVEL" {
			switch value {
			case "debug", "info", "warn", "error":
				return value, nil
			default:
				return "", fmt.Errorf("%w: '%v' is not a valid log level", apperrors.ErrInvalidLogLevel, value)
			}
		}

		return value, nil
	} else {
		if key == "POSTGRES_DB" || key == "POSTGRES_USER" || key == "POSTGRES_PASSWORD" || key == "S3_ACCESS_KEY_ID" || key == "S3_SECRET_ACCESS_KEY" || key == "S3_URL" {
			return "", fmt.Errorf("%w: '%v' can not be empty", apperrors.ErrEnvRequired, key)
		}
	}

	return fallback, nil
}

// getEnvInt returns the value of the key converted to int if it exists, but
// will return the value of the fallback if it doesn't exist
func getEnvInt(key string, fallback int) (int, error) {
	if value, exists := os.LookupEnv(key); exists {
		res, err := strconv.Atoi(value)
		if err != nil {
			return 0, fmt.Errorf("%w: '%v' is not valid '%v'", apperrors.ErrInvalidDataType, value, key)
		}

		// Port validation (recommendation: 1024 - 65535)
		if strings.Contains(key, "PORT") && (res < 1024 || res > 65535) {
			return 0, fmt.Errorf("%w: port '%v' is invalid, please use port 1024 - 65535", apperrors.ErrOutOfRangePort, res)
		}

		return res, nil
	}

	return fallback, nil
}
