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

	println("register player:", c.PlayerID, "total:", len(h.clients))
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

func (h *Hub) BroadcastAll(msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, c := range h.clients {
		select {
		case c.Send <- msg:
		default:
		}
	}
}
