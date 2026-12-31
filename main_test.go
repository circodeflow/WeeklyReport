package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestServerLifecycle(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("LISTEN_ADDR", "127.0.0.1:0")
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if err := run(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "weekly-report.db")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LISTEN_ADDR", "invalid")
	if err := run(t.Context()); err == nil {
		t.Fatal("invalid address accepted")
	}
	t.Setenv("DATA_DIR", filepath.Join(dir, "secret.key"))
	if err := run(t.Context()); err == nil {
		t.Fatal("file accepted as data directory")
	}
}
