package middleware

import (
	"testing"
	"time"
)

func TestBroadcasterDoesNotBlockOnSlowClient(t *testing.T) {
	broadcaster := NewBroadcaster()
	client := make(chan string, 1)
	broadcaster.AddClient(client)

	done := make(chan struct{})
	go func() {
		broadcaster.SendUpdate()
		broadcaster.SendUpdate()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("SendUpdate blocked on a full client channel")
	}

	if message := <-client; message != tasksUpdatedMessage {
		t.Fatalf("message = %q, want %q", message, tasksUpdatedMessage)
	}
}

func TestBroadcasterRemoveClientIsIdempotent(t *testing.T) {
	broadcaster := NewBroadcaster()
	client := make(chan string, 1)
	broadcaster.AddClient(client)

	broadcaster.RemoveClient(client)
	broadcaster.RemoveClient(client)
	broadcaster.SendUpdate()

	if _, ok := <-client; ok {
		t.Fatal("removed client channel is still open")
	}
}
