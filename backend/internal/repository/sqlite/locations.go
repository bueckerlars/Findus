package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"findus/backend/internal/domain"
)

type LocationRepo struct{ db DBConn }

func NewLocationRepo(db *sql.DB) *LocationRepo { return &LocationRepo{db: db} }

// NewLocationRepoConn wraps any DBConn (e.g. *sql.Tx).
func NewLocationRepoConn(c DBConn) *LocationRepo { return &LocationRepo{db: c} }

func (r *LocationRepo) Create(ctx context.Context, l *domain.Location) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO locations (id, name, parent_id, description, icon, qr_token, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		l.ID, l.Name, strPtr(l.ParentID), l.Description, nullIfEmpty(l.Icon), l.QRToken, formatTime(l.CreatedAt), formatTime(l.UpdatedAt))
	return err
}

func (r *LocationRepo) GetByID(ctx context.Context, id string) (*domain.Location, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, name, parent_id, description, icon, qr_token, created_at, updated_at FROM locations WHERE id = ?`, id)
	return scanLocation(row)
}

func (r *LocationRepo) GetByQRToken(ctx context.Context, token string) (*domain.Location, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, name, parent_id, description, icon, qr_token, created_at, updated_at FROM locations WHERE qr_token = ?`, token)
	return scanLocation(row)
}

func (r *LocationRepo) Update(ctx context.Context, l *domain.Location) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE locations SET name=?, parent_id=?, description=?, icon=?, updated_at=? WHERE id=?`,
		l.Name, strPtr(l.ParentID), l.Description, nullIfEmpty(l.Icon), formatTime(l.UpdatedAt), l.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *LocationRepo) Delete(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM locations WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *LocationRepo) ListChildren(ctx context.Context, parentID *string) ([]domain.Location, error) {
	var rows *sql.Rows
	var err error
	if parentID == nil {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, name, parent_id, description, icon, qr_token, created_at, updated_at FROM locations WHERE parent_id IS NULL ORDER BY name`)
	} else {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, name, parent_id, description, icon, qr_token, created_at, updated_at FROM locations WHERE parent_id = ? ORDER BY name`, *parentID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Location
	for rows.Next() {
		l, err := scanLocation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *l)
	}
	return out, rows.Err()
}

func (r *LocationRepo) ListRecentByUpdated(ctx context.Context, limit int) ([]domain.Location, error) {
	if limit <= 0 || limit > 100 {
		limit = 12
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, parent_id, description, icon, qr_token, created_at, updated_at
		FROM locations ORDER BY updated_at DESC, id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Location
	for rows.Next() {
		l, err := scanLocation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *l)
	}
	return out, rows.Err()
}

func (r *LocationRepo) ListAll(ctx context.Context, limit int) ([]domain.Location, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, parent_id, description, icon, qr_token, created_at, updated_at
		FROM locations ORDER BY name LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Location
	for rows.Next() {
		l, err := scanLocation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *l)
	}
	return out, rows.Err()
}

// ListAllExport returns all locations (admin export); no row cap.
func (r *LocationRepo) ListAllExport(ctx context.Context) ([]domain.Location, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, parent_id, description, icon, qr_token, created_at, updated_at
		FROM locations ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Location
	for rows.Next() {
		l, err := scanLocation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *l)
	}
	return out, rows.Err()
}

func (r *LocationRepo) Count(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM locations`).Scan(&n)
	return n, err
}

func (r *LocationRepo) ChildCountsByParentID(ctx context.Context) (map[string]int64, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT parent_id, COUNT(*) FROM locations WHERE parent_id IS NOT NULL GROUP BY parent_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]int64)
	for rows.Next() {
		var parentID string
		var n int64
		if err := rows.Scan(&parentID, &n); err != nil {
			return nil, err
		}
		out[parentID] = n
	}
	return out, rows.Err()
}

func (r *LocationRepo) ItemCountsByLocationID(ctx context.Context) (map[string]int64, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT location_id, COUNT(*) FROM items GROUP BY location_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]int64)
	for rows.Next() {
		var id string
		var n int64
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

func (r *LocationRepo) PathFromRoot(ctx context.Context, id string) ([]domain.LocationPathElement, error) {
	rows, err := r.db.QueryContext(ctx, `
		WITH RECURSIVE anc(id, name, icon, parent_id, depth) AS (
			SELECT id, name, icon, parent_id, 0 FROM locations WHERE id = ?
			UNION ALL
			SELECT l.id, l.name, l.icon, l.parent_id, anc.depth + 1 FROM locations l INNER JOIN anc ON l.id = anc.parent_id
		)
		SELECT id, name, COALESCE(icon, '') FROM anc ORDER BY depth DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.LocationPathElement
	for rows.Next() {
		var e domain.LocationPathElement
		if err := rows.Scan(&e.ID, &e.Name, &e.Icon); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, domain.ErrNotFound
	}
	return out, nil
}

func scanLocation(sc interface {
	Scan(dest ...any) error
}) (*domain.Location, error) {
	var l domain.Location
	var parent, icon sql.NullString
	var created, updated string
	err := sc.Scan(&l.ID, &l.Name, &parent, &l.Description, &icon, &l.QRToken, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	l.ParentID = sqlNullString(parent)
	l.Icon = icon.String
	l.CreatedAt, err = parseTime(created)
	if err != nil {
		return nil, fmt.Errorf("created_at: %w", err)
	}
	l.UpdatedAt, err = parseTime(updated)
	if err != nil {
		return nil, fmt.Errorf("updated_at: %w", err)
	}
	return &l, nil
}

// PathsFor loads the root-to-leaf path of every given location with one query.
func (r *LocationRepo) PathsFor(ctx context.Context, ids []string) (map[string][]domain.LocationPathElement, error) {
	out := make(map[string][]domain.LocationPathElement, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	ph, args := placeholders(len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := r.db.QueryContext(ctx, `
		WITH RECURSIVE anc(start_id, id, name, icon, parent_id, depth) AS (
			SELECT id, id, name, icon, parent_id, 0 FROM locations WHERE id IN (`+ph+`)
			UNION ALL
			SELECT anc.start_id, l.id, l.name, l.icon, l.parent_id, anc.depth + 1 FROM locations l INNER JOIN anc ON l.id = anc.parent_id
		)
		SELECT start_id, id, name, COALESCE(icon, '') FROM anc ORDER BY start_id, depth DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var start string
		var e domain.LocationPathElement
		if err := rows.Scan(&start, &e.ID, &e.Name, &e.Icon); err != nil {
			return nil, err
		}
		out[start] = append(out[start], e)
	}
	return out, rows.Err()
}

// LocationHit is a name match with its direct item count.
type LocationHit struct {
	ID        string
	Name      string
	Icon      string
	ItemCount int
}

// SearchByName finds locations whose name contains q (case-insensitive), best prefix matches first.
func (r *LocationRepo) SearchByName(ctx context.Context, q string, limit int) ([]LocationHit, error) {
	esc := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)
	rows, err := r.db.QueryContext(ctx, `
		SELECT l.id, l.name, COALESCE(l.icon, ''), (SELECT COUNT(*) FROM items i WHERE i.location_id = l.id)
		FROM locations l WHERE l.name LIKE ? ESCAPE '\'
		ORDER BY l.name LIKE ? ESCAPE '\' DESC, l.name COLLATE NOCASE LIMIT ?`, "%"+esc+"%", esc+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LocationHit
	for rows.Next() {
		var h LocationHit
		if err := rows.Scan(&h.ID, &h.Name, &h.Icon, &h.ItemCount); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
