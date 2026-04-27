package websocket

import (
	"github.com/gorilla/websocket"
)

type Client struct {
	PlayerID  string
	AccountID string
	Conn      *websocket.Conn
	Send      chan []byte
	Hub       *Hub
}
