package websocket

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"

	actiondomain "github.com/n9d3/openworld/internal/domain/action"
	inventorydomain "github.com/n9d3/openworld/internal/domain/inventory"
	playerdomain "github.com/n9d3/openworld/internal/domain/player"
	"github.com/n9d3/openworld/internal/domain/world"
	jwtinfra "github.com/n9d3/openworld/internal/infrastructure/security/jwt"
	"github.com/n9d3/openworld/internal/shared/jsonutil"
	"github.com/n9d3/openworld/internal/usecase/craft"
	gatheruc "github.com/n9d3/openworld/internal/usecase/gather"
)

type Handler struct {
	Logger        zerolog.Logger
	Hub           *Hub
	State         *StateStore
	ActionStore   actiondomain.Store
	JWT           *jwtinfra.Service
	PlayerRepo    playerdomain.Repository
	InventoryRepo inventorydomain.Repository
	GatherUC      *gatheruc.Usecase
	CraftUC       *craft.Usecase
	World         *world.World
}

func NewHandler(
	logger zerolog.Logger,
	hub *Hub,
	state *StateStore,
	actionStore actiondomain.Store,
	jwtSvc *jwtinfra.Service,
	playerRepo playerdomain.Repository,
	inventoryRepo inventorydomain.Repository,
	gatherUC *gatheruc.Usecase,
	craftUC *craft.Usecase,
	world *world.World,
) *Handler {
	return &Handler{
		Logger:        logger,
		Hub:           hub,
		State:         state,
		ActionStore:   actionStore,
		JWT:           jwtSvc,
		PlayerRepo:    playerRepo,
		InventoryRepo: inventoryRepo,
		GatherUC:      gatherUC,
		CraftUC:       craftUC,
		World:         world,
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (h *Handler) Connect(c echo.Context) error {
	token := c.QueryParam("token")
	if token == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "missing token")
	}

	claims, err := h.JWT.Parse(token)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
	}

	if claims.PlayerID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "player not created yet")
	}

	conn, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}

	client := &Client{
		PlayerID:  claims.PlayerID,
		AccountID: claims.AccountID,
		Conn:      conn,
		Send:      make(chan []byte, 256),
		Hub:       h.Hub,
	}

	h.Hub.Register(client)
	SendResourceSnapshot(h.Hub, client.PlayerID, h.World.ListResources())
	ctx := c.Request().Context()
	h.ensureStarterTools(ctx, client.PlayerID)
	inv, err := h.InventoryRepo.List(ctx, client.PlayerID)
	if err == nil {
		h.Hub.SendTo(client.PlayerID, MustMessage(Message{
			Type: MessageTypeInventorySnapshot,
			Data: jsonutil.MustRawMessage(inv),
		}))
	}

	var x, y, z float64
	playerName := "Unknown"

	p, err := h.PlayerRepo.GetByID(c.Request().Context(), client.PlayerID)
	if err == nil {
		x = p.PosX
		y = p.PosY
		z = p.PosZ
		playerName = p.Name
	} else {
		h.Logger.Warn().
			Err(err).
			Str("playerID", client.PlayerID).
			Msg("load player position failed, use default position")
	}

	y = h.World.GetHeight(x, z)
	self := h.State.SetInitialPlayer(client.PlayerID, playerName, x, y, z)

	initMsg := MustMessage(Message{
		Type: "world.init",
		Data: jsonutil.MustRawMessage(map[string]any{
			"self":      self,
			"players":   h.State.ListPlayersExcept(client.PlayerID),
			"resources": h.World.ListResources(),
			"map":       h.World.MapSnapshot(),
		}),
	})

	client.Send <- initMsg

	h.Hub.BroadcastExcept(client.PlayerID, MustMessage(Message{
		Type: MessageTypePlayerJoined,
		Data: jsonutil.MustRawMessage(map[string]any{
			"player": self,
		}),
	}))

	h.Logger.Info().
		Str("playerID", client.PlayerID).
		Msg("ws connected")

	go h.writePump(client)
	go h.readPump(client)

	return nil
}

func (h *Handler) ensureStarterTools(ctx context.Context, playerID string) {
	if h.InventoryRepo == nil {
		return
	}

	inv, err := h.InventoryRepo.List(ctx, playerID)
	if err != nil {
		return
	}

	for _, itemID := range []string{"axe", "pickaxe"} {
		if inv[itemID] > 0 {
			continue
		}

		if err := h.InventoryRepo.AddItem(ctx, playerID, itemID, 1); err != nil {
			h.Logger.Warn().Err(err).Str("playerID", playerID).Str("itemID", itemID).Msg("add starter tool failed")
		}
	}
}

func (h *Handler) readPump(c *Client) {
	defer func() {
		if !c.Hub.Unregister(c) {
			_ = c.Conn.Close()
			return
		}

		h.savePositionOnDisconnect(c)
		h.State.Remove(c.PlayerID)

		if h.ActionStore != nil {
			h.ActionStore.Clear(c.PlayerID)
		}

		_ = c.Conn.Close()

		h.Hub.BroadcastAll(MustMessage(Message{
			Type: MessageTypePlayerLeft,
			Data: jsonutil.MustRawMessage(map[string]any{
				"playerId": c.PlayerID,
			}),
		}))

		h.Logger.Info().
			Str("playerID", c.PlayerID).
			Msg("ws disconnected")
	}()

	c.Conn.SetReadLimit(4096)
	_ = c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		return c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	})

	for {
		_, raw, err := c.Conn.ReadMessage()
		if err != nil {
			return
		}

		var msg Message
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		h.handleMessage(c, msg)
	}
}

func (h *Handler) savePositionOnDisconnect(c *Client) {
	pos, ok := h.State.GetPosition(c.PlayerID)
	if !ok {
		return
	}

	if err := h.PlayerRepo.UpdatePosition(context.Background(), c.PlayerID, pos.X, pos.Y, pos.Z); err != nil {
		h.Logger.Error().
			Err(err).
			Str("playerID", c.PlayerID).
			Msg("save disconnect position failed")
	}
}

func (h *Handler) writePump(c *Client) {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		_ = c.Conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.Send:
			if !ok {
				_ = c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.Conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}

		case <-ticker.C:
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
