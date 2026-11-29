package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"findus/backend/internal/domain"
	"findus/backend/internal/repository"
)

const (
	filterDefaultLimit = 100
	filterMaxLimit     = 500
	searchHitCap       = 200
)

var itemSortColumns = map[string]string{
	"":        "i.name COLLATE NOCASE",
	"name":    "i.name COLLATE NOCASE",
	"updated": "i.updated_at",
	"created": "i.created_at",
	"id":      "i.id",
}

func (r *ItemRepo) ListFiltered(ctx context.Context, f repository.ItemFilter) ([]domain.Item, int, error) {
	col, ok := itemSortColumns[f.Sort]
	if !ok {
		return nil, 0, fmt.Errorf("%w: sort", domain.ErrValidation)
	}
	if f.Limit <= 0 {
		f.Limit = filterDefaultLimit
	}
	if f.Limit > filterMaxLimit {
		f.Limit = filterMaxLimit
	}
	if f.Offset < 0 {
		f.Offset = 0
	}

	var where []string
	var args []any
	if strings.TrimSpace(f.Query) != "" {
		hits, err := r.searchItemsAdvanced(ctx, f.Query, searchHitCap)
		if err != nil {
			return nil, 0, err
		}
		if len(hits) == 0 {
			return []domain.Item{}, 0, nil
		}
		ph, a := placeholders(len(hits))
		for i := range hits {
			a[i] = hits[i].ID
		}
		where, args = append(where, "i.id IN ("+ph+")"), append(args, a...)
	}
	if f.LocationID != "" {
		if f.Recursive {
			where = append(where, `i.location_id IN (WITH RECURSIVE sub(id) AS (SELECT ? UNION ALL SELECT l.id FROM locations l INNER JOIN sub ON l.parent_id = sub.id) SELECT id FROM sub)`)
		} else {
			where = append(where, "i.location_id = ?")
		}
		args = append(args, f.LocationID)
	}
	if len(f.LabelIDs) > 0 {
		ph, a := placeholders(len(f.LabelIDs))
		for i, id := range f.LabelIDs {
			a[i] = id
		}
		where, args = append(where, "EXISTS (SELECT 1 FROM item_labels il WHERE il.item_id = i.id AND il.label_id IN ("+ph+"))"), append(args, a...)
	}
	if f.Template != "" {
		where, args = append(where, "i.template_type = ?"), append(args, f.Template)
	}
	if f.HasPhoto != nil {
		if *f.HasPhoto {
			where = append(where, "COALESCE(i.photo_path, '') <> ''")
		} else {
			where = append(where, "COALESCE(i.photo_path, '') = ''")
		}
	}
	if f.UpdatedSince != nil {
		where, args = append(where, "i.updated_at >= ?"), append(args, formatTime(*f.UpdatedSince))
	}
	clause := ""
	if len(where) > 0 {
		clause = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM items i`+clause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	dir := "ASC"
	if f.Desc {
		dir = "DESC"
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT i.id, i.name, i.description, i.location_id, i.template_type, i.template_data, i.additional_data, i.photo_path, i.qr_token, i.created_at, i.updated_at
		FROM items i`+clause+` ORDER BY `+col+` `+dir+`, i.id `+dir+` LIMIT ? OFFSET ?`,
		append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.Item{}
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *it)
	}
	return out, total, rows.Err()
}

func (r *ItemRepo) ListLabelsForItems(ctx context.Context, itemIDs []string) (map[string][]domain.Label, error) {
	out := make(map[string][]domain.Label, len(itemIDs))
	if len(itemIDs) == 0 {
		return out, nil
	}
	ph, args := placeholders(len(itemIDs))
	for i, id := range itemIDs {
		args[i] = id
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT il.item_id, l.id, l.name, l.color, l.default_template_type
		FROM item_labels il INNER JOIN labels l ON l.id = il.label_id
		WHERE il.item_id IN (`+ph+`) ORDER BY l.name`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var itemID string
		var lb domain.Label
		var dtp *string
		if err := rows.Scan(&itemID, &lb.ID, &lb.Name, &lb.Color, &dtp); err != nil {
			return nil, err
		}
		lb.DefaultTemplateType = dtp
		out[itemID] = append(out[itemID], lb)
	}
	return out, rows.Err()
}

// MoveMany updates every existing item in a single transaction; ids that do not exist are returned.
func (r *ItemRepo) MoveMany(ctx context.Context, ids []string, locationID string, at time.Time) ([]string, error) {
	db, ok := r.db.(interface {
		BeginTx(context.Context, *sql.TxOptions) (*sql.Tx, error)
	})
	if !ok {
		return nil, fmt.Errorf("MoveMany requires *sql.DB pool")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	var missing []string
	for _, id := range ids {
		res, err := tx.ExecContext(ctx, `UPDATE items SET location_id=?, updated_at=? WHERE id=?`, locationID, formatTime(at), id)
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			missing = append(missing, id)
		}
	}
	return missing, tx.Commit()
}
