package app

import (
	"context"
	"net/http"
	"testing"
)

func TestRunHTTPServerStopsWithContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := RunHTTPServer(ctx, "127.0.0.1:0", http.NewServeMux()); err != nil {
		t.Fatalf("RunHTTPServer() error: %v", err)
	}
}
