package world

type World struct{}

func NewWorld() *World {
	return &World{}
}

// MVP：先全部地面高度 = 0
func (w *World) GetHeight(x, z float64) float64 {
	return 0
}
