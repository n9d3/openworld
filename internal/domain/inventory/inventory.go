package inventory

import "errors"

var ErrNotEnoughItems = errors.New("not enough items")

type ItemID string

type ItemStack struct {
	ItemID ItemID `json:"itemId"`
	Qty    int    `json:"qty"`
}

type Inventory struct {
	items map[ItemID]int
}

func NewInventory() *Inventory {
	return &Inventory{
		items: make(map[ItemID]int),
	}
}

func NewInventoryFromMap(m map[string]int) *Inventory {
	inv := NewInventory()

	for k, v := range m {
		if v <= 0 {
			continue
		}

		inv.items[ItemID(k)] = v
	}

	return inv
}

func (i *Inventory) Add(itemID ItemID, qty int) {
	if qty <= 0 {
		return
	}

	i.items[itemID] += qty
}

func (i *Inventory) Remove(itemID ItemID, qty int) bool {
	if qty <= 0 {
		return false
	}

	if i.items[itemID] < qty {
		return false
	}

	i.items[itemID] -= qty

	if i.items[itemID] <= 0 {
		delete(i.items, itemID)
	}

	return true
}

func (i *Inventory) HasEnough(itemID ItemID, qty int) bool {
	if qty <= 0 {
		return true
	}

	return i.items[itemID] >= qty
}

func (i *Inventory) Snapshot() map[string]int {
	result := make(map[string]int, len(i.items))

	for k, v := range i.items {
		result[string(k)] = v
	}

	return result
}

func (i *Inventory) Items() []ItemStack {
	result := make([]ItemStack, 0, len(i.items))

	for k, v := range i.items {
		result = append(result, ItemStack{
			ItemID: k,
			Qty:    v,
		})
	}

	return result
}
