package common

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestConfigureLogging(t *testing.T) {
	previous := slog.Default()
	defer slog.SetDefault(previous)
	for _, level := range []string{"", "info", "debug"} {
		var out bytes.Buffer
		if err := ConfigureLogging(&out, level); err != nil {
			t.Fatal(err)
		}
		slog.Debug("diagnostic")
		slog.Error("failure")
		if strings.Contains(out.String(), "diagnostic") != (level == "debug") {
			t.Fatalf("unexpected debug filtering: %s", out.String())
		}
		if !strings.Contains(out.String(), "failure") {
			t.Fatal("error was filtered")
		}
	}
	if ConfigureLogging(&bytes.Buffer{}, "invalid") == nil {
		t.Fatal("invalid level accepted")
	}
}
