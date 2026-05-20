package middleware

import (
	"sync"

	"github.com/rs/zerolog/log"
)

type Broadcaster struct {
	clients map[chan string]struct{}
	mu      sync.Mutex
}

var GlobalBroadcaster = &Broadcaster{
	clients: make(map[chan string]struct{}),
}

func (b *Broadcaster) SendUpdate() {
	log.Info().Msg("SSE: broadcasting tasks-updated")
	b.mu.Lock()
	defer b.mu.Unlock()

	msg := `{"type":"tasks-updated"}`
	for ch := range b.clients {
		select {
		case ch <- msg:
		default:
		}
	}
}

func (b *Broadcaster) AddClient(ch chan string) {
	b.mu.Lock()
	b.clients[ch] = struct{}{}
	b.mu.Unlock()
}

func (b *Broadcaster) RemoveClient(ch chan string) {
	b.mu.Lock()
	delete(b.clients, ch)
	close(ch)
	b.mu.Unlock()
}
