package repository

import (
	"context"
	"time"

	"findus/backend/internal/domain"
)

type UserRepository interface {
	Count(ctx context.Context) (int64, error)
	Create(ctx context.Context, u *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	List(ctx context.Context) ([]domain.User, error)
	// Delete removes the account; sessions, invites, group links and MCP access go with it (ON DELETE CASCADE).
	Delete(ctx context.Context, id string) error
	Update(ctx context.Context, u *domain.User) error
	// BumpSessionVersion invalidates all sessions of a user and returns the new version.
	BumpSessionVersion(ctx context.Context, id string) (int, error)
}

type LocationRepository interface {
	Create(ctx context.Context, l *domain.Location) error
	GetByID(ctx context.Context, id string) (*domain.Location, error)
	GetByQRToken(ctx context.Context, token string) (*domain.Location, error)
	Update(ctx context.Context, l *domain.Location) error
	Delete(ctx context.Context, id string) error
	ListChildren(ctx context.Context, parentID *string) ([]domain.Location, error)
	PathFromRoot(ctx context.Context, id string) ([]domain.LocationPathElement, error)
	PathsFor(ctx context.Context, ids []string) (map[string][]domain.LocationPathElement, error)
	ListRecentByUpdated(ctx context.Context, limit int) ([]domain.Location, error)
	ListAll(ctx context.Context, limit int) ([]domain.Location, error)
	ListAllExport(ctx context.Context) ([]domain.Location, error)
	// ChildCountsByParentID returns how many locations have each parent_id (direct children only).
	ChildCountsByParentID(ctx context.Context) (map[string]int64, error)
	// ItemCountsByLocationID returns how many items sit directly in each location (zero counts are omitted).
	ItemCountsByLocationID(ctx context.Context) (map[string]int64, error)
	Count(ctx context.Context) (int64, error)
}

// ItemFilter narrows ListFiltered. Zero values mean "no filter".
type ItemFilter struct {
	Query        string   // full-text search (same ranking source as /api/search, capped at 200 hits)
	LocationID   string   // items in this location ...
	Recursive    bool     // ... and all its descendants
	LabelIDs     []string // item has ANY of these labels
	Template     string
	HasPhoto     *bool
	UpdatedSince *time.Time // only items updated at or after this instant
	Sort         string     // name (default), updated, created, id
	Desc         bool
	Limit        int // default 100, max 500
	Offset       int
}

type ItemRepository interface {
	Create(ctx context.Context, it *domain.Item) error
	GetByID(ctx context.Context, id string) (*domain.Item, error)
	GetByQRToken(ctx context.Context, token string) (*domain.Item, error)
	Update(ctx context.Context, it *domain.Item) error
	Delete(ctx context.Context, id string) error
	ListByLocation(ctx context.Context, locationID string) ([]domain.Item, error)
	Search(ctx context.Context, q string, limit int) ([]domain.Item, error)
	ListAll(ctx context.Context, limit int) ([]domain.Item, error)
	ListAllExport(ctx context.Context) ([]domain.Item, error)
	ListItemLabelPairs(ctx context.Context) ([]ItemLabelPair, error)
	ListRecentByUpdated(ctx context.Context, limit int) ([]domain.Item, error)
	Count(ctx context.Context) (int64, error)
	ReplaceItemLabels(ctx context.Context, itemID string, labelIDs []string) error
	ListLabelsForItem(ctx context.Context, itemID string) ([]domain.Label, error)
	CountByTemplateType(ctx context.Context, templateType string) (int64, error)
	ReassignTemplateType(ctx context.Context, fromID, toID string) error
	// ListFiltered returns one page of items matching f plus the total number of matches.
	ListFiltered(ctx context.Context, f ItemFilter) ([]domain.Item, int, error)
	// ListLabelsForItems batch-loads labels per item id.
	ListLabelsForItems(ctx context.Context, itemIDs []string) (map[string][]domain.Label, error)
	// MoveMany sets location_id on all items in one transaction and returns the ids that do not exist.
	MoveMany(ctx context.Context, ids []string, locationID string, at time.Time) (missing []string, err error)
	UpdateItemSearchDenorm(ctx context.Context, itemID, searchLabels, searchLocation, searchBody string) error
	UpdateSearchLocationForItemsAtLocation(ctx context.Context, locationID, searchLocation string) error
	// MigrateItemPrimaryKeys runs inside a new DB transaction (PRAGMA foreign_keys=OFF) and updates item_labels then items.
	MigrateItemPrimaryKeys(ctx context.Context, rows []domain.ItemIDMigration) error
}

type ItemQRTokenReservationRepository interface {
	Reserve(ctx context.Context, itemID, token string) error
	GetTokenByItemID(ctx context.Context, itemID string) (string, bool, error)
	GetItemIDByToken(ctx context.Context, token string) (string, bool, error)
}

// ItemAttachmentRepository stores per-item file attachments (metadata + relative storage path).
type ItemAttachmentRepository interface {
	ListByItemID(ctx context.Context, itemID string) ([]domain.ItemAttachment, error)
	GetByID(ctx context.Context, id string) (*domain.ItemAttachment, error)
	Create(ctx context.Context, a *domain.ItemAttachment) error
	UpdateTitle(ctx context.Context, id string, title string) error
	DeleteByID(ctx context.Context, id string) error
}

// ItemLabelPair is one item_labels row.
type ItemLabelPair struct {
	ItemID  string
	LabelID string
}

type ItemTemplateRepository interface {
	List(ctx context.Context) ([]domain.ItemTemplate, error)
	GetByID(ctx context.Context, id string) (*domain.ItemTemplate, error)
	Create(ctx context.Context, t *domain.ItemTemplate) error
	Update(ctx context.Context, t *domain.ItemTemplate) error
	Delete(ctx context.Context, id string) error
}

type InviteRepository interface {
	Create(ctx context.Context, inv *domain.Invite) error
	GetByToken(ctx context.Context, token string) (*domain.Invite, error)
	MarkUsed(ctx context.Context, id string, at time.Time) error
	Revoke(ctx context.Context, id string, at time.Time) error
	ListRecent(ctx context.Context, limit int) ([]domain.Invite, error)
}

type SettingsRepository interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string) error
}

// PermissionGroupRepository manages RBAC groups and user assignments.
type PermissionGroupRepository interface {
	EffectivePermissions(ctx context.Context, userID string) ([]domain.Permission, error)
	ListGroupsForUser(ctx context.Context, userID string) ([]domain.PermissionGroup, error)
	ListGroups(ctx context.Context) ([]domain.PermissionGroup, error)
	ListMemberCounts(ctx context.Context) (map[string]int64, error)
	GetGroup(ctx context.Context, id string) (*domain.PermissionGroup, error)
	GetGroupPermissions(ctx context.Context, groupID string) ([]domain.Permission, error)
	ListUserGroupIDs(ctx context.Context) (map[string][]string, error)
	CreateGroup(ctx context.Context, g *domain.PermissionGroup) error
	UpdateGroup(ctx context.Context, g *domain.PermissionGroup) error
	DeleteGroup(ctx context.Context, id string) error
	ReplaceGroupPermissions(ctx context.Context, groupID string, perms []domain.Permission) error
	ReplaceUserGroups(ctx context.Context, userID string, groupIDs []string) error
}
