package websocket

type PlayerView struct {
	PlayerID string  `json:"playerId"`
	Name     string  `json:"name"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Z        float64 `json:"z"`
}
