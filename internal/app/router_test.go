package app

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"kuske/internal/handler/middleware"

	"github.com/gin-gonic/gin"
)

func TestTasksEventsWritesInitialEventAndStopsOnDisconnect(t *testing.T) {
	gin.SetMode(gin.TestMode)
	broadcaster := middleware.NewBroadcaster()
	router := gin.New()
	router.GET("/events", tasksEvents(broadcaster))

	ctx, cancel := context.WithCancel(context.Background())
	request := httptest.NewRequest("GET", "/events", nil).WithContext(ctx)
	response := httptest.NewRecorder()
	done := make(chan struct{})

	go func() {
		router.ServeHTTP(response, request)
		close(done)
	}()
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("SSE handler did not stop after disconnect")
	}

	if contentType := response.Header().Get("Content-Type"); contentType != "text/event-stream" {
		t.Fatalf("Content-Type = %q, want text/event-stream", contentType)
	}
	if body := response.Body.String(); !strings.Contains(body, `{"type":"connected"}`) {
		t.Fatalf("initial SSE event missing: %q", body)
	}
}
