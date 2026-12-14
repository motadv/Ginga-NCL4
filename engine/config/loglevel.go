package config

import (
	"fmt"
	"log/slog"
	"strings"
)

const LogLevelUsage = "log level: debug, info, warn or error (default NCL_LOG_LEVEL, else warn)"

func LogLevel(flag string, lookup func(string) (string, bool)) (slog.Level, error) {
	name := flag
	if name == "" {
		name, _ = lookup("NCL_LOG_LEVEL")
	}
	switch strings.ToLower(name) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn", "":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	}
	return 0, fmt.Errorf("log level %q: want debug, info, warn or error", name)
}
