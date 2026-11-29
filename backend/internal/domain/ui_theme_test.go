package domain

import "testing"

func TestNormalizeUITheme(t *testing.T) {
	cases := map[string]string{
		"dark-coral": "dark-coral",
		"default":    DefaultUITheme,
		"rose-night": "dark-berry",
		"ocean":      "light-petrol",
		"dark-":      DefaultUITheme,
		"neon-pink":  DefaultUITheme,
		"":           DefaultUITheme,
	}
	for in, want := range cases {
		if got := NormalizeUITheme(in); got != want {
			t.Errorf("NormalizeUITheme(%q) = %q, want %q", in, got, want)
		}
	}
	if ValidUITheme("light-neon") || !ValidUITheme("night") || !ValidUITheme("system-blue") {
		t.Error("ValidUITheme allowlist wrong")
	}
}

func TestNormalizeUINav(t *testing.T) {
	cases := map[string]string{
		"":                       DefaultUINav,
		"x,y":                    DefaultUINav,
		"labels,!places":         "labels,!places,items,scan,tools",
		"scan,scan,!scan,items":  "scan,items,places,tools,!labels",
		" tools , search,places": "tools,places,items,scan,!labels",
	}
	for in, want := range cases {
		if got := NormalizeUINav(in); got != want {
			t.Errorf("NormalizeUINav(%q) = %q, want %q", in, got, want)
		}
	}
}
