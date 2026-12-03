package config

import (
	"io"
	"log/slog"
	"strings"
)

// sensitiveKeys is a map of sensitive keys that should be redacted in logs
// Will be updated to include more sensitive keys as needed
// The keys are stored in lowercase for case-insensitive comparison
var sensitiveKeys = map[string]bool{
	"password":      true,
	"token":         true,
	"access_token":  true,
	"refresh_token": true,
	"authorization": true,
	"secret":        true,
	"api_key":       true,
	"cookie":        true,
}

// redact is a function that redacts sensitive information from logs
// It checks if the attribute key is in the sensitiveKeys map and replaces its value with "[REDACTED]"
// This function is used as a ReplaceAttr function in slog.HandlerOptions
func redact(groups []string, a slog.Attr) slog.Attr {
	if sensitiveKeys[strings.ToLower(a.Key)] {
		return slog.String(a.Key, "[REDACTED]")
	}
	return a
}

// LogInit initializes the logger based on the provided configuration and output writer
func LogInit(cfg *Config, w io.Writer) {
	isProd := cfg.AppEnv == "production"

	var lvl slog.Level

	// Default log level based on APP_ENV
	// LevelInfo for production, LevelDebug for development
	lvl = slog.LevelInfo
	if !isProd {
		lvl = slog.LevelDebug
	}

	// Override log level if LOG_LEVEL is set in the environment
	if cfg.LogLevel != "" {
		lvl.UnmarshalText([]byte(cfg.LogLevel))
	}

	opts := &slog.HandlerOptions{
		Level:       lvl,
		ReplaceAttr: redact,
	}

	// Set the log handler based on the environment
	var h slog.Handler
	if isProd {
		h = slog.NewJSONHandler(w, opts)
	} else {
		h = slog.NewTextHandler(w, opts)
	}

	slog.SetDefault(slog.New(h))
}
