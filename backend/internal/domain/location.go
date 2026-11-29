package domain

import (
	"fmt"
	"strings"
	"time"
)

type Location struct {
	ID          string
	Name        string
	ParentID    *string
	Description string
	// Icon is a key from LocationIcons; empty means the default place icon.
	Icon      string
	QRToken   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// LocationPathElement is one segment from root to leaf (root first).
type LocationPathElement struct {
	ID   string
	Name string
	Icon string
}

// LocationIcons is the allowlist of icon keys; keep in sync with frontend/src/utils/placeIcons.ts.
var LocationIcons = map[string]bool{
	"house": true, "room": true, "sofa": true, "bed": true, "kitchen": true, "bath": true,
	"desk": true, "garage": true, "workshop": true, "cellar": true, "attic": true, "garden": true,
	"balcony": true, "wardrobe": true, "shelf": true, "drawer": true, "box": true, "crate": true,
	"bag": true, "fridge": true, "laundry": true, "toy": true, "bin": true, "place": true,
}

// NormalizeLocationIcon returns the icon key ("" and "place" mean the default) or ErrValidation.
func NormalizeLocationIcon(icon string) (string, error) {
	icon = strings.TrimSpace(icon)
	if icon == "" || icon == "place" {
		return "", nil
	}
	if !LocationIcons[icon] {
		return "", fmt.Errorf("%w: icon", ErrValidation)
	}
	return icon, nil
}
