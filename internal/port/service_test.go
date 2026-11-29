package port

import (
	"encoding/json"
	"testing"
	"time"
)

func TestPatchTaskRequestOptionalTime(t *testing.T) {
	t.Run("omitted", func(t *testing.T) {
		var req PatchTaskRequest
		if err := json.Unmarshal([]byte(`{"status":"done"}`), &req); err != nil {
			t.Fatalf("Unmarshal() error: %v", err)
		}
		if req.Deadline.Set {
			t.Fatal("omitted deadline was marked as set")
		}
	})

	t.Run("null clears value", func(t *testing.T) {
		var req PatchTaskRequest
		if err := json.Unmarshal([]byte(`{"deadline":null}`), &req); err != nil {
			t.Fatalf("Unmarshal() error: %v", err)
		}
		if !req.Deadline.Set || req.Deadline.Value != nil {
			t.Fatalf("deadline = %#v, want explicit nil", req.Deadline)
		}
	})

	t.Run("timestamp sets value", func(t *testing.T) {
		var req PatchTaskRequest
		if err := json.Unmarshal([]byte(`{"deadline":"2026-12-10T12:00:00Z"}`), &req); err != nil {
			t.Fatalf("Unmarshal() error: %v", err)
		}
		want := time.Date(2026, time.December, 10, 12, 0, 0, 0, time.UTC)
		if !req.Deadline.Set || req.Deadline.Value == nil || !req.Deadline.Value.Equal(want) {
			t.Fatalf("deadline = %#v, want %s", req.Deadline, want)
		}
	})
}
