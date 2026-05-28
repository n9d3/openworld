// internal/infrastructure/persistence/sqlstore/inventory_repo.go
package sqlstore

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	inventorydomain "github.com/n9d3/openworld/internal/domain/inventory"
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

	res, err := r.DB.ExecContext(ctx, `
		UPDATE inventories
		SET amount = amount - ?
		WHERE player_id = ? AND item_code = ? AND amount >= ?
	`, qty, playerID, itemID, qty)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return inventorydomain.ErrNotEnoughItems
	}

	return nil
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

func (r *InventoryRepo) ApplyChanges(
	ctx context.Context,
	playerID string,
	consume []inventorydomain.ItemStack,
	produce []inventorydomain.ItemStack,
) (map[string]int, error) {
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	for _, item := range consume {
		if item.Qty <= 0 {
			continue
		}

		res, err := tx.ExecContext(ctx, `
			UPDATE inventories
			SET amount = amount - ?, updated_at = CURRENT_TIMESTAMP
			WHERE player_id = ? AND item_code = ? AND amount >= ?
		`, item.Qty, playerID, string(item.ItemID), item.Qty)
		if err != nil {
			return nil, err
		}

		affected, err := res.RowsAffected()
		if err != nil {
			return nil, err
		}
		if affected == 0 {
			return nil, inventorydomain.ErrNotEnoughItems
		}
	}

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM inventories
		WHERE player_id = ? AND amount <= 0
	`, playerID); err != nil {
		return nil, err
	}

	for _, item := range produce {
		if item.Qty <= 0 {
			continue
		}

		id := fmt.Sprintf("%s_%s", playerID, item.ItemID)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO inventories (id, player_id, item_code, amount, created_at, updated_at)
			VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT(player_id, item_code)
			DO UPDATE SET amount = amount + ?, updated_at = CURRENT_TIMESTAMP
		`, id, playerID, string(item.ItemID), item.Qty, item.Qty); err != nil {
			return nil, err
		}
	}

	inv, err := listInventory(ctx, tx, playerID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	committed = true

	return inv, nil
}

func listInventory(ctx context.Context, q sqlx.QueryerContext, playerID string) (map[string]int, error) {
	rows, err := q.QueryxContext(ctx, `SELECT item_code, amount FROM inventories WHERE player_id = ?`, playerID)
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

	return result, rows.Err()
}
