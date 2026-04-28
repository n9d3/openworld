package player

import "github.com/n9d3/openworld/internal/domain/item"

type Inventory struct {
	items map[item.ItemID]int64
}

func NewInventory() *Inventory {
	return &Inventory{
		items: make(map[item.ItemID]int64),
	}
}

func (inv *Inventory) Add(drops []item.ItemStack) {
	for _, d := range drops {
		inv.items[d.ItemID] += d.Qty
	}
}

func (inv *Inventory) Snapshot() map[item.ItemID]int64 {
	result := make(map[item.ItemID]int64)
	for k, v := range inv.items {
		result[k] = v
	}
	return result
}
