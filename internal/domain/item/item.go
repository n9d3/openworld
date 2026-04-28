package item

type ItemID string

const (
	ItemWood  ItemID = "wood"
	ItemStone ItemID = "stone"
)

type ItemStack struct {
	ItemID ItemID `json:"itemId"`
	Qty    int64  `json:"qty"`
}
