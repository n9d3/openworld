package websocket

import (
	"sync"
)

type Hub struct {
	mu      sync.RWMutex
	clients map[string]*Client
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]*Client),
	}
}

func (h *Hub) Register(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[c.PlayerID] = c
}

func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if old, ok := h.clients[c.PlayerID]; ok && old == c {
		delete(h.clients, c.PlayerID)
		close(c.Send)
	}
}

func (h *Hub) BroadcastExcept(senderPlayerID string, msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for playerID, c := range h.clients {
		if playerID == senderPlayerID {
			continue
		}

		select {
		case c.Send <- msg:
		default:
		}
	}
}
