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

	RequiredTool       string
	PreferredTool      string
	BaseGatherDuration time.Duration
	ToolGatherDuration time.Duration
}

var DefaultResourceConfigs = []ResourceConfig{
	{
		Type:         ResourceTypeTree,
		Count:        10,
		RespawnAfter: 10 * time.Second,
		MinX:         -42,
		MaxX:         42,
		MinZ:         -42,
		MaxZ:         42,
		Drops: []ResourceDrop{
			{ItemID: item.ItemWood, Qty: 3},
		},
		RequiredTool:       "",
		PreferredTool:      "axe",
		BaseGatherDuration: 2 * time.Second,
		ToolGatherDuration: 800 * time.Millisecond,
	},
	{
		Type:         ResourceTypeRock,
		Count:        6,
		RespawnAfter: 15 * time.Second,
		MinX:         -42,
		MaxX:         42,
		MinZ:         -42,
		MaxZ:         42,
		Drops: []ResourceDrop{
			{ItemID: item.ItemStone, Qty: 2},
		},
		RequiredTool:       "pickaxe",
		PreferredTool:      "pickaxe",
		BaseGatherDuration: 0,
		ToolGatherDuration: 1200 * time.Millisecond,
	},
}
