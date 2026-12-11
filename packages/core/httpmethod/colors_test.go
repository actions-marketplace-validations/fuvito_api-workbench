package httpmethod

import (
	"regexp"
	"testing"
)

func TestEveryMethodHasBothColours(t *testing.T) {
	// the HTML report appends two hex digits for a tinted background, so only #rrggbb works
	hex := regexp.MustCompile(`^#[0-9a-f]{6}$`)
	want := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", Other}
	for _, method := range want {
		c, ok := colors[method]
		if !ok || !hex.MatchString(c.Dark) || !hex.MatchString(c.Light) {
			t.Errorf("%s: %+v", method, c)
		}
	}
	if len(colors) != len(want) {
		t.Errorf("colors.json has %d entries, want %d", len(colors), len(want))
	}
	if ColorOf("get") != colors["GET"] || ColorOf("TRACE") != colors[Other] {
		t.Error("lookup by case or fallback")
	}
}
