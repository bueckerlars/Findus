package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"findus/backend/internal/domain"
	"findus/backend/internal/repository"
)

type Inventory struct {
	Locations    repository.LocationRepository
	Items        repository.ItemRepository
	ItemQRTokens repository.ItemQRTokenReservationRepository
	Labels       repository.LabelRepository
	Templates    repository.ItemTemplateRepository
	Settings     repository.SettingsRepository

	// ItemAttachments is optional for tests; when nil, attachment APIs should not be registered.
	ItemAttachments repository.ItemAttachmentRepository
	// AttachmentPostProcessor optional hook after successful create (e.g. OCR); nil uses a no-op.
	AttachmentPostProcessor AttachmentPostProcessor
}

func (s *Inventory) CreateLocation(ctx context.Context, name, description, icon string, parentID *string) (*domain.Location, error) {
	name = trim(name, 1, 200)
	if name == "" {
		return nil, fmt.Errorf("%w: name", domain.ErrValidation)
	}
	icon, err := domain.NormalizeLocationIcon(icon)
	if err != nil {
		return nil, err
	}
	if parentID != nil && *parentID != "" {
		if _, err := s.Locations.GetByID(ctx, *parentID); err != nil {
			return nil, err
		}
	} else {
		parentID = nil
	}
	now := time.Now().UTC()
	loc := &domain.Location{
		ID:          newID(),
		Name:        name,
		ParentID:    parentID,
		Description: trim(description, 0, 2000),
		Icon:        icon,
		QRToken:     newID(),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.Locations.Create(ctx, loc); err != nil {
		return nil, err
	}
	return loc, nil
}

// UpdateLocation sets name, description and parent; a nil icon keeps the current one, "" resets it to the default.
func (s *Inventory) UpdateLocation(ctx context.Context, id, name, description string, icon *string, parentID *string) (*domain.Location, error) {
	l, err := s.Locations.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	name = trim(name, 1, 200)
	if name == "" {
		return nil, fmt.Errorf("%w: name", domain.ErrValidation)
	}
	if icon != nil {
		if l.Icon, err = domain.NormalizeLocationIcon(*icon); err != nil {
			return nil, err
		}
	}
	if parentID != nil && *parentID == id {
		return nil, fmt.Errorf("%w: parent", domain.ErrValidation)
	}
	if parentID != nil && *parentID != "" {
		if err := s.assertNoCycle(ctx, id, *parentID); err != nil {
			return nil, err
		}
		if _, err := s.Locations.GetByID(ctx, *parentID); err != nil {
			return nil, err
		}
	} else {
		parentID = nil
	}
	l.Name = name
	l.Description = trim(description, 0, 2000)
	l.ParentID = parentID
	l.UpdatedAt = time.Now().UTC()
	if err := s.Locations.Update(ctx, l); err != nil {
		return nil, err
	}
	if err := s.refreshSearchLocationsForSubtree(ctx, l.ID); err != nil {
		return nil, err
	}
	return l, nil
}

func (s *Inventory) assertNoCycle(ctx context.Context, locID, newParentID string) error {
	cur := newParentID
	for i := 0; i < 1000; i++ {
		if cur == locID {
			return fmt.Errorf("%w: cycle", domain.ErrValidation)
		}
		p, err := s.Locations.GetByID(ctx, cur)
		if err != nil {
			return err
		}
		if p.ParentID == nil || *p.ParentID == "" {
			return nil
		}
		cur = *p.ParentID
	}
	return fmt.Errorf("%w: depth", domain.ErrValidation)
}

func (s *Inventory) DeleteLocation(ctx context.Context, id string) error {
	ch, err := s.Locations.ListChildren(ctx, &id)
	if err != nil {
		return err
	}
	if len(ch) > 0 {
		return fmt.Errorf("%w: has children", domain.ErrValidation)
	}
	items, err := s.Items.ListByLocation(ctx, id)
	if err != nil {
		return err
	}
	if len(items) > 0 {
		return fmt.Errorf("%w: has items", domain.ErrValidation)
	}
	return s.Locations.Delete(ctx, id)
}

func (s *Inventory) validateLabelRefs(ctx context.Context, labelIDs []string) error {
	if s.Labels == nil {
		if len(labelIDs) > 0 {
			return fmt.Errorf("%w: labels not configured", domain.ErrValidation)
		}
		return nil
	}
	for _, id := range labelIDs {
		if _, err := s.Labels.GetByID(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Inventory) CreateItem(ctx context.Context, name, description, locationID string, tt domain.TemplateType, td, additional json.RawMessage, labelIDs []string) (*domain.Item, error) {
	return s.CreateItemFromQR(ctx, "", name, description, locationID, tt, td, additional, labelIDs)
}

// CreateItemFromQR creates the item a printed label reserved qrToken for, using the ID on that label.
// An empty qrToken takes the first ID that no printed label reserved.
func (s *Inventory) CreateItemFromQR(ctx context.Context, qrToken, name, description, locationID string, tt domain.TemplateType, td, additional json.RawMessage, labelIDs []string) (*domain.Item, error) {
	reservedID := ""
	if qrToken != "" {
		if s.ItemQRTokens == nil {
			return nil, fmt.Errorf("%w: qr reservations", domain.ErrValidation)
		}
		id, ok, err := s.ItemQRTokens.GetItemIDByToken(ctx, qrToken)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("%w: qr token", domain.ErrNotFound)
		}
		reservedID = id
	}
	name = trim(name, 1, 200)
	if name == "" {
		return nil, fmt.Errorf("%w: name", domain.ErrValidation)
	}
	if _, err := s.Locations.GetByID(ctx, locationID); err != nil {
		return nil, err
	}
	if err := s.ensureTemplateType(ctx, tt); err != nil {
		return nil, err
	}
	if len(additional) == 0 {
		additional = json.RawMessage(`{}`)
	}
	if err := ValidateAdditionalJSON(additional); err != nil {
		return nil, err
	}
	ids := dedupeStrings(labelIDs)
	if err := s.validateLabelRefs(ctx, ids); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	var it *domain.Item
	var createErr error
	// Retries cover a concurrent create taking the same free ID.
	for attempt := 0; attempt < 12; attempt++ {
		itemID, token := reservedID, qrToken
		if reservedID == "" {
			next, err := s.firstFreeItemID(ctx)
			if err != nil {
				return nil, err
			}
			itemID, token = next, newID()
		}
		cand := &domain.Item{
			ID:             itemID,
			Name:           name,
			Description:    trim(description, 0, 5000),
			LocationID:     locationID,
			TemplateType:   tt,
			TemplateData:   td,
			AdditionalData: additional,
			QRToken:        token,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		createErr = s.Items.Create(ctx, cand)
		if createErr == nil {
			it = cand
			break
		}
		if reservedID != "" || !isSQLiteUniqueViolation(createErr) {
			return nil, createErr
		}
	}
	if it == nil {
		return nil, createErr
	}
	if err := s.Items.ReplaceItemLabels(ctx, it.ID, ids); err != nil {
		return nil, err
	}
	if err := s.refreshItemSearchDenorm(ctx, it.ID); err != nil {
		return nil, err
	}
	return it, nil
}

func (s *Inventory) UpdateItem(ctx context.Context, id, name, description, locationID string, tt domain.TemplateType, td, additional json.RawMessage, labelIDs []string) (*domain.Item, error) {
	it, err := s.Items.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if _, err := s.Locations.GetByID(ctx, locationID); err != nil {
		return nil, err
	}
	name = trim(name, 1, 200)
	if name == "" {
		return nil, fmt.Errorf("%w: name", domain.ErrValidation)
	}
	if len(additional) == 0 {
		additional = json.RawMessage(`{}`)
	}
	if err := ValidateAdditionalJSON(additional); err != nil {
		return nil, err
	}
	ids := dedupeStrings(labelIDs)
	if err := s.validateLabelRefs(ctx, ids); err != nil {
		return nil, err
	}
	if err := s.ensureTemplateType(ctx, tt); err != nil {
		return nil, err
	}
	it.Name = name
	it.Description = trim(description, 0, 5000)
	it.LocationID = locationID
	it.TemplateType = tt
	it.TemplateData = td
	it.AdditionalData = additional
	it.UpdatedAt = time.Now().UTC()
	if err := s.Items.Update(ctx, it); err != nil {
		return nil, err
	}
	if err := s.Items.ReplaceItemLabels(ctx, it.ID, ids); err != nil {
		return nil, err
	}
	if err := s.refreshItemSearchDenorm(ctx, it.ID); err != nil {
		return nil, err
	}
	return it, nil
}

// MoveItem puts an item into another location and leaves everything else untouched.
func (s *Inventory) MoveItem(ctx context.Context, id, locationID string) error {
	it, err := s.Items.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if _, err := s.Locations.GetByID(ctx, locationID); err != nil {
		return err
	}
	it.LocationID = locationID
	it.UpdatedAt = time.Now().UTC()
	if err := s.Items.Update(ctx, it); err != nil {
		return err
	}
	return s.refreshItemSearchDenorm(ctx, it.ID)
}

// MoveFailure names an item a bulk move could not handle.
type MoveFailure struct {
	ItemID string `json:"item_id"`
	Error  string `json:"error"`
}

const maxBulkMove = 500

// MoveItems moves many items into one location in a single transaction. An unknown location fails the
// whole call; unknown item ids are reported per item and do not stop the others.
func (s *Inventory) MoveItems(ctx context.Context, ids []string, locationID string) (int, []MoveFailure, error) {
	seen := make(map[string]bool, len(ids))
	uniq := make([]string, 0, len(ids))
	for _, id := range ids {
		if id = strings.TrimSpace(id); id != "" && !seen[id] {
			seen[id] = true
			uniq = append(uniq, id)
		}
	}
	if len(uniq) == 0 || len(uniq) > maxBulkMove {
		return 0, nil, fmt.Errorf("%w: item_ids", domain.ErrValidation)
	}
	if _, err := s.Locations.GetByID(ctx, locationID); err != nil {
		return 0, nil, err
	}
	missing, err := s.Items.MoveMany(ctx, uniq, locationID, time.Now().UTC())
	if err != nil {
		return 0, nil, err
	}
	gone := make(map[string]bool, len(missing))
	failures := make([]MoveFailure, 0, len(missing))
	for _, id := range missing {
		gone[id] = true
		failures = append(failures, MoveFailure{ItemID: id, Error: domain.ErrNotFound.Error()})
	}
	moved := 0
	for _, id := range uniq {
		if gone[id] {
			continue
		}
		moved++
		// The move is committed; a stale search column must not turn it into a failure.
		if err := s.refreshItemSearchDenorm(ctx, id); err != nil {
			failures = append(failures, MoveFailure{ItemID: id, Error: "moved, search index refresh failed"})
		}
	}
	return moved, failures, nil
}

func (s *Inventory) DeleteItem(ctx context.Context, id string) error {
	return s.Items.Delete(ctx, id)
}

func (s *Inventory) ListLabels(ctx context.Context) ([]domain.Label, error) {
	if s.Labels == nil {
		return nil, nil
	}
	return s.Labels.ListAll(ctx)
}

func (s *Inventory) CreateLabel(ctx context.Context, name, color string, defaultTemplate *string) (*domain.Label, error) {
	if s.Labels == nil {
		return nil, fmt.Errorf("%w: labels", domain.ErrValidation)
	}
	name = trim(name, 1, 120)
	if name == "" {
		return nil, fmt.Errorf("%w: name", domain.ErrValidation)
	}
	color = strings.TrimSpace(color)
	if color == "" {
		color = "#64748b"
	}
	if utf8.RuneCountInString(color) > 32 {
		return nil, fmt.Errorf("%w: color", domain.ErrValidation)
	}
	var dtp *string
	if defaultTemplate != nil {
		t := strings.TrimSpace(*defaultTemplate)
		if t != "" {
			ref, err := s.resolveDefaultTemplate(ctx, t)
			if err != nil {
				return nil, err
			}
			dtp = ref
		}
	}
	now := time.Now().UTC()
	l := &domain.Label{
		ID:                  newID(),
		Name:                name,
		Color:               color,
		DefaultTemplateType: dtp,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if err := s.Labels.Create(ctx, l); err != nil {
		return nil, err
	}
	return l, nil
}

func (s *Inventory) UpdateLabel(ctx context.Context, id, name, color string, defaultTemplate *string) (*domain.Label, error) {
	if s.Labels == nil {
		return nil, fmt.Errorf("%w: labels", domain.ErrValidation)
	}
	l, err := s.Labels.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	name = trim(name, 1, 120)
	if name == "" {
		return nil, fmt.Errorf("%w: name", domain.ErrValidation)
	}
	color = strings.TrimSpace(color)
	if color == "" {
		color = "#64748b"
	}
	if utf8.RuneCountInString(color) > 32 {
		return nil, fmt.Errorf("%w: color", domain.ErrValidation)
	}
	var dtp *string
	if defaultTemplate != nil {
		t := strings.TrimSpace(*defaultTemplate)
		if t != "" {
			ref, err := s.resolveDefaultTemplate(ctx, t)
			if err != nil {
				return nil, err
			}
			dtp = ref
		}
	}
	l.Name = name
	l.Color = color
	l.DefaultTemplateType = dtp
	l.UpdatedAt = time.Now().UTC()
	if err := s.Labels.Update(ctx, l); err != nil {
		return nil, err
	}
	return l, nil
}

func (s *Inventory) DeleteLabel(ctx context.Context, id string) error {
	if s.Labels == nil {
		return fmt.Errorf("%w: labels", domain.ErrValidation)
	}
	return s.Labels.Delete(ctx, id)
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]struct{})
	var out []string
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func trim(s string, minLen, maxLen int) string {
	s = strings.TrimSpace(s)
	if maxLen > 0 && len(s) > maxLen {
		s = s[:maxLen]
	}
	_ = minLen
	return s
}
