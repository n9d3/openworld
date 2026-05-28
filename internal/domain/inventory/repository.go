package inventory

import "context"

type Repository interface {
	AddItem(ctx context.Context, playerID, itemCode string, amount int) error
	RemoveItem(ctx context.Context, playerID string, itemID string, qty int) error
	ApplyChanges(ctx context.Context, playerID string, consume []ItemStack, produce []ItemStack) (map[string]int, error)
	List(ctx context.Context, playerID string) (map[string]int, error)
}
