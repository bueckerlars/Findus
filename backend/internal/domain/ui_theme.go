package domain

import "strings"

// UI theme persisted in users.ui_theme and sent as JSON field "theme".
// Format: "<mode>-<accent>", e.g. "system-petrol". Mode follows the OS when "system".

const DefaultUITheme = "system-petrol"

var uiThemeModes = map[string]struct{}{"light": {}, "dark": {}, "system": {}}

var uiThemeAccents = map[string]struct{}{"petrol": {}, "blue": {}, "coral": {}, "violet": {}, "berry": {}}

// legacyUIThemes maps the ten named themes of the first design to the closest mode and accent.
// "default" was never picked by hand (it is the column default), so it gets the new default.
var legacyUIThemes = map[string]string{
	"default":      DefaultUITheme,
	"ocean":        "light-petrol",
	"forest":       "light-petrol",
	"amber":        "light-coral",
	"rose":         "light-berry",
	"night":        "dark-blue",
	"ocean-night":  "dark-petrol",
	"forest-night": "dark-petrol",
	"amber-night":  "dark-coral",
	"rose-night":   "dark-berry",
}

func validModernUITheme(id string) bool {
	mode, accent, ok := strings.Cut(id, "-")
	if !ok {
		return false
	}
	_, okMode := uiThemeModes[mode]
	_, okAccent := uiThemeAccents[accent]
	return okMode && okAccent
}

// ValidUITheme reports whether id is a theme the API accepts (current format or a legacy name).
func ValidUITheme(id string) bool {
	if validModernUITheme(id) {
		return true
	}
	_, ok := legacyUIThemes[id]
	return ok
}

// NormalizeUITheme returns id in the current format: legacy names are mapped, anything else becomes DefaultUITheme.
func NormalizeUITheme(id string) string {
	if validModernUITheme(id) {
		return id
	}
	if v, ok := legacyUIThemes[id]; ok {
		return v
	}
	return DefaultUITheme
}

// Sidebar / tab bar entries a user can show, hide and reorder. "search" and "settings" are always shown and not stored.
var uiNavEntries = map[string]struct{}{"places": {}, "items": {}, "scan": {}, "tools": {}, "labels": {}}

// DefaultUINav is the nav preference for users who never changed it. "!" marks a hidden entry.
const DefaultUINav = "places,items,scan,tools,!labels"

// NormalizeUINav returns a valid nav preference ("places,items,!labels", order = display order).
// Unknown or duplicate entries are dropped; missing entries are appended in default order (shown unless default-hidden).
// An empty or fully invalid value becomes DefaultUINav.
func NormalizeUINav(s string) string {
	seen := map[string]bool{}
	out := make([]string, 0, len(uiNavEntries))
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		id := strings.TrimPrefix(part, "!")
		if _, ok := uiNavEntries[id]; !ok || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, part)
	}
	if len(out) == 0 {
		return DefaultUINav
	}
	for _, part := range strings.Split(DefaultUINav, ",") {
		if !seen[strings.TrimPrefix(part, "!")] {
			out = append(out, part)
		}
	}
	return strings.Join(out, ",")
}
