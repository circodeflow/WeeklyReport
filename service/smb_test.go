package service

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
)

func TestSMBErrorRedactsPassword(t *testing.T) {
	c := SMBConfig{Password: "sensitive-value"}
	got := SMBError(c, errors.New("failed sensitive-value sensitive-value"))
	if strings.Contains(got, c.Password) || !strings.Contains(got, "[REDACTED]") {
		t.Fatal(got)
	}
}

func TestSMBTCPFailureHasStage(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := connectSMB(ctx, SMBConfig{Host: "127.0.0.1", Port: 445, Share: "reports", Username: "writer", Dialect: "3.1.1"})
	if err == nil || !strings.Contains(err.Error(), "TCP连接失败") {
		t.Fatalf("missing connection stage: %v", err)
	}
	var op *net.OpError
	if !errors.As(err, &op) {
		t.Fatalf("underlying network error lost: %v", err)
	}
}
