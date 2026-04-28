package websocket

import (
	"github.com/n9d3/openworld/internal/domain/world"
	"github.com/n9d3/openworld/internal/shared/jsonutil"
)

func SendResourceSnapshot(hub *Hub, playerID string, resources []world.ResourceNode) {
	hub.SendTo(playerID, MustMessage(Message{
		Type: MessageTypeResourceSnapshot,
		Data: jsonutil.MustRawMessage(map[string]any{
			"resources": resources,
		}),
	}))
}
