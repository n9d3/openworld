package world

import (
	"time"

	"github.com/n9d3/openworld/internal/domain/item"
)

type ResourceConfig struct {
	Type         ResourceType
	Count        int
	RespawnAfter time.Duration

	MinX float64
	MaxX float64
	MinZ float64
	MaxZ float64

	Drops []ResourceDrop
}

var DefaultResourceConfigs = []ResourceConfig{
	{
		Type:         ResourceTypeTree,
		Count:        10,
		RespawnAfter: 10 * time.Second,
		MinX:         -20,
		MaxX:         20,
		MinZ:         -20,
		MaxZ:         20,
		Drops: []ResourceDrop{
			{ItemID: item.ItemWood, Qty: 3},
		},
	},
	{
		Type:         ResourceTypeRock,
		Count:        6,
		RespawnAfter: 15 * time.Second,
		MinX:         -20,
		MaxX:         20,
		MinZ:         -20,
		MaxZ:         20,
		Drops: []ResourceDrop{
			{ItemID: item.ItemStone, Qty: 2},
		},
	},
}
