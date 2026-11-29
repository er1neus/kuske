package middleware

import (
	"sync"

	"github.com/rs/zerolog/log"
)

type Broadcaster struct {
	clients map[chan string]struct{}
	mu      sync.Mutex
}

const tasksUpdatedMessage = `{"type":"tasks-updated"}`

func NewBroadcaster() *Broadcaster {
	return &Broadcaster{clients: make(map[chan string]struct{})}
}

var GlobalBroadcaster = NewBroadcaster()

func (b *Broadcaster) SendUpdate() {
	log.Debug().Msg("SSE: broadcasting tasks-updated")
	b.mu.Lock()
	defer b.mu.Unlock()

	for ch := range b.clients {
		select {
		case ch <- tasksUpdatedMessage:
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
	if _, ok := b.clients[ch]; ok {
		delete(b.clients, ch)
		close(ch)
	}
	b.mu.Unlock()
}
