package common

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
)

// ConfigureLogging controls application diagnostics without enabling SQL/body dumps.
func ConfigureLogging(w io.Writer, value string) error {
	level := slog.LevelInfo
	if value = strings.TrimSpace(value); value != "" {
		if err := level.UnmarshalText([]byte(value)); err != nil {
			return fmt.Errorf("无效的 LOG_LEVEL %q，请使用 debug、info、warn 或 error", value)
		}
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level})))
	return nil
}
