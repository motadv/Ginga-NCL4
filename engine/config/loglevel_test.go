package config_test

import (
	"log/slog"
	"testing"

	"ncl4/engine/config"
)

func TestLogLevel(t *testing.T) {
	cases := []struct {
		name, flag, env string
		want            slog.Level
	}{
		{"default", "", "", slog.LevelWarn},
		{"from the environment", "", "debug", slog.LevelDebug},
		{"the flag over the environment", "error", "debug", slog.LevelError},
		{"info", "info", "", slog.LevelInfo},
		{"any case", "WARN", "", slog.LevelWarn},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			lookup := func(string) (string, bool) { return c.env, c.env != "" }
			got, err := config.LogLevel(c.flag, lookup)
			if err != nil || got != c.want {
				t.Errorf("LogLevel(%q, NCL_LOG_LEVEL=%q) = %v, %v; want %v", c.flag, c.env, got, err, c.want)
			}
		})
	}
}

func TestLogLevel_RefusesAnUnknownLevel(t *testing.T) {
	if _, err := config.LogLevel("verbose", func(string) (string, bool) { return "", false }); err == nil {
		t.Error("LogLevel(\"verbose\") gave no error")
	}
}
