package client

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"kuske/internal/port"
)

func TestAPIDoMapsNotFoundStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
	}))
	defer server.Close()

	api := New(server.URL, "test-token")
	err := api.do(context.Background(), http.MethodGet, "/missing", nil, nil)
	if !errors.Is(err, port.ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}
