package inventory

import "context"

type Repository interface {
	AddItem(ctx context.Context, playerID, itemCode string, amount int) error
	List(ctx context.Context, playerID string) (map[string]int, error)
}
