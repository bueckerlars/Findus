package service_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"findus/backend/internal/domain"
	"findus/backend/internal/repository/sqlite"
	"findus/backend/internal/service"
)

func newTestInventory(db *sql.DB) *service.Inventory {
	return &service.Inventory{
		Locations: sqlite.NewLocationRepo(db),
		Items:     sqlite.NewItemRepo(db),
		Labels:    sqlite.NewLabelRepo(db),
		Templates: sqlite.NewItemTemplateRepo(db),
		Settings:  sqlite.NewSettingsRepo(db),
	}
}

func runImportWithTx(t *testing.T, ctx context.Context, db *sql.DB, mainInv *service.Inventory, bundle *service.InventoryExportBundle) {
	t.Helper()
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	invTx := &service.Inventory{
		Locations: sqlite.NewLocationRepoConn(tx),
		Items:     sqlite.NewItemRepoConn(tx),
		Labels:    sqlite.NewLabelRepoConn(tx),
		Templates: sqlite.NewItemTemplateRepoConn(tx),
		Settings:  sqlite.NewSettingsRepoConn(tx),
	}
	_, err = invTx.ImportInventoryBundle(ctx, bundle)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	require.NoError(t, mainInv.PostInventoryImportSearchRefresh(ctx, bundle))
}

func TestInventoryExportImportRoundtripJSON(t *testing.T) {
	ctx := context.Background()
	dir1 := t.TempDir()
	db1, err := sqlite.OpenDB(ctx, dir1)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db1.Close() })

	inv1 := newTestInventory(db1)
	parent := "loc_basement"
	_, err = inv1.CreateLocation(ctx, "ZetaImportChild", "import test child", "", &parent)
	require.NoError(t, err)

	bundle, err := inv1.BuildInventoryExportBundle(ctx)
	require.NoError(t, err)
	require.NoError(t, service.ValidateInventoryImportBundle(bundle))

	dir2 := t.TempDir()
	db2, err := sqlite.OpenDB(ctx, dir2)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db2.Close() })

	inv2 := newTestInventory(db2)
	runImportWithTx(t, ctx, db2, inv2, bundle)

	locs, err := inv2.Locations.ListAllExport(ctx)
	require.NoError(t, err)
	var found bool
	for _, l := range locs {
		if l.Name == "ZetaImportChild" {
			found = true
			break
		}
	}
	require.True(t, found, "imported location missing on target db")
}

func TestInventoryExportCSVZipRoundtrip(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sqlite.OpenDB(ctx, dir)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	inv := newTestInventory(db)
	bundle, err := inv.BuildInventoryExportBundle(ctx)
	require.NoError(t, err)
	zb, err := service.EncodeInventoryCSVZIP(bundle)
	require.NoError(t, err)
	b2, err := service.DecodeInventoryCSVZIP(zb)
	require.NoError(t, err)
	require.Equal(t, bundle.ExportVersion, b2.ExportVersion)
	require.Equal(t, len(bundle.Items), len(b2.Items))
	require.Equal(t, len(bundle.Locations), len(b2.Locations))
}

func TestInventoryImportItemWithLabels(t *testing.T) {
	ctx := context.Background()
	dir1 := t.TempDir()
	db1, err := sqlite.OpenDB(ctx, dir1)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db1.Close() })
	inv1 := newTestInventory(db1)

	lbs, err := inv1.ListLabels(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, lbs)
	labelID := lbs[0].ID

	parent := "loc_basement"
	loc, err := inv1.CreateLocation(ctx, "LabelImportLoc", "x", "", &parent)
	require.NoError(t, err)

	it, err := inv1.CreateItem(ctx, "LabelledThing", "d", loc.ID, domain.TemplateType("standard"), json.RawMessage(`{}`), json.RawMessage(`{}`), []string{labelID})
	require.NoError(t, err)

	bundle, err := inv1.BuildInventoryExportBundle(ctx)
	require.NoError(t, err)

	dir2 := t.TempDir()
	db2, err := sqlite.OpenDB(ctx, dir2)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db2.Close() })
	inv2 := newTestInventory(db2)
	runImportWithTx(t, ctx, db2, inv2, bundle)

	got, err := inv2.Items.GetByID(ctx, it.ID)
	require.NoError(t, err)
	require.Equal(t, "LabelledThing", got.Name)
	lb2, err := inv2.Items.ListLabelsForItem(ctx, it.ID)
	require.NoError(t, err)
	require.NotEmpty(t, lb2)
}

func TestLocationIconValidateUpdateExport(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.OpenDB(ctx, t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	inv := newTestInventory(db)

	_, err = inv.CreateLocation(ctx, "Bad", "", "rocket", nil)
	require.ErrorIs(t, err, domain.ErrValidation)

	l, err := inv.CreateLocation(ctx, "Keller2", "", "cellar", nil)
	require.NoError(t, err)
	got, err := inv.Locations.GetByID(ctx, l.ID)
	require.NoError(t, err)
	require.Equal(t, "cellar", got.Icon)

	_, err = inv.UpdateLocation(ctx, l.ID, "Keller2", "", ptr("nope"), nil)
	require.ErrorIs(t, err, domain.ErrValidation)
	_, err = inv.UpdateLocation(ctx, l.ID, "Keller2", "", ptr("garage"), nil)
	require.NoError(t, err)
	got, _ = inv.Locations.GetByID(ctx, l.ID)
	require.Equal(t, "garage", got.Icon)
	_, err = inv.UpdateLocation(ctx, l.ID, "Keller2", "", ptr(""), nil)
	require.NoError(t, err)
	got, _ = inv.Locations.GetByID(ctx, l.ID)
	require.Equal(t, "", got.Icon)
	_, err = inv.UpdateLocation(ctx, l.ID, "Keller2", "", ptr("box"), nil)
	require.NoError(t, err)
	// Omitted icon (nil) keeps the stored one.
	_, err = inv.UpdateLocation(ctx, l.ID, "Keller3", "", nil, nil)
	require.NoError(t, err)
	got, _ = inv.Locations.GetByID(ctx, l.ID)
	require.Equal(t, "box", got.Icon)

	bundle, err := inv.BuildInventoryExportBundle(ctx)
	require.NoError(t, err)
	zb, err := service.EncodeInventoryCSVZIP(bundle)
	require.NoError(t, err)
	b2, err := service.DecodeInventoryCSVZIP(zb)
	require.NoError(t, err)

	for name, b := range map[string]*service.InventoryExportBundle{"json": bundle, "csv": b2} {
		db2, err := sqlite.OpenDB(ctx, t.TempDir())
		require.NoError(t, err)
		t.Cleanup(func() { _ = db2.Close() })
		inv2 := newTestInventory(db2)
		runImportWithTx(t, ctx, db2, inv2, b)
		g, err := inv2.Locations.GetByID(ctx, l.ID)
		require.NoError(t, err, name)
		require.Equal(t, "box", g.Icon, name)
	}
}

func ptr(s string) *string { return &s }
