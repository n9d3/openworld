// internal/infrastructure/persistence/sqlstore/inventory_repo.go
package sqlstore

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type InventoryRepo struct {
	DB *sqlx.DB
}

func (r *InventoryRepo) AddItem(ctx context.Context, playerID, item string, amount int) error {
	const q = `
INSERT INTO inventories (id, player_id, item_code, amount, created_at, updated_at)
VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT(player_id, item_code)
DO UPDATE SET amount = amount + ?, updated_at = CURRENT_TIMESTAMP;
`
	_, err := r.DB.ExecContext(ctx, q, playerID+"_"+item, playerID, item, amount, amount)
	return err
}

func (r *InventoryRepo) RemoveItem(ctx context.Context, playerID string, itemID string, qty int) error {
	if qty <= 0 {
		return nil
	}

	_, err := r.DB.ExecContext(ctx, `
		UPDATE inventories
		SET amount = amount - ?
		WHERE player_id = ? AND item_code = ? AND amount >= ?
	`, qty, playerID, itemID, qty)

	return err
}

func (r *InventoryRepo) List(ctx context.Context, playerID string) (map[string]int, error) {
	const q = `SELECT item_code, amount FROM inventories WHERE player_id = ?`

	rows, err := r.DB.QueryxContext(ctx, q, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]int)
	for rows.Next() {
		var item string
		var amount int
		if err := rows.Scan(&item, &amount); err != nil {
			return nil, err
		}
		result[item] = amount
	}
	return result, nil
}
