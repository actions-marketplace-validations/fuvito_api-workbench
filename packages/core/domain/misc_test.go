package domain_test

import (
	"strings"
	"testing"
	"time"

	"github.com/fuvito/api-workbench/packages/core/domain"
)

func TestTimingTotalMs(t *testing.T) {
	if got := (domain.Timing{DNSMs: 1, ConnectMs: 2, TLSMs: 3, TTFBMs: 4, TransferMs: 5}).TotalMs(); got != 15 {
		t.Errorf("got %d", got)
	}
	if (domain.Timing{}).TotalMs() != 0 {
		t.Error("zero timing")
	}
}

func TestResponseHelpers(t *testing.T) {
	r := &domain.Response{StatusCode: 204, Body: []byte("héllo"), Duration: time.Second}
	if r.BodyString() != "héllo" {
		t.Errorf("BodyString: %q", r.BodyString())
	}
	for code, want := range map[int]bool{199: false, 200: true, 299: true, 300: false, 404: false} {
		if (&domain.Response{StatusCode: code}).IsSuccess() != want {
			t.Errorf("IsSuccess(%d) should be %v", code, want)
		}
	}
	if (&domain.Response{}).BodyString() != "" {
		t.Error("nil body should be empty string")
	}
}

func TestDefaultSettings(t *testing.T) {
	s := domain.DefaultSettings()
	if s.Theme != "light" || s.FontSize != 13 || s.DefaultTimeoutMs != 30000 {
		t.Errorf("defaults: %+v", s)
	}
	if s.ProxyURL != "" || s.TLSSkipVerify || s.TelemetryEnabled {
		t.Errorf("privacy-sensitive options must default off: %+v", s)
	}
}

func TestNewWorkspace(t *testing.T) {
	w := domain.NewWorkspace("proj")
	if w.Name != "proj" || w.SchemaVersion != domain.CurrentSchemaVersion {
		t.Errorf("%+v", w)
	}
}

func TestCleanHiddenSections(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want string
	}{
		{"nothing", nil, ""},
		{"known names come back in the bar's order", []string{"cli", "scenarios"}, "scenarios,cli"},
		{"a name twice is kept once", []string{"cli", "cli", "cli"}, "cli"},
		{"unknown names and sections that cannot be hidden are dropped", []string{"workspace", "settings", "help", "nope", "", "coverage"}, "coverage"},
		{"case matters: only the exact names", []string{"CLI", "Scenarios"}, ""},
	}
	for _, c := range cases {
		if got := strings.Join(domain.CleanHiddenSections(c.in), ","); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
	if len(domain.DefaultSettings().HiddenSections) != 0 {
		t.Error("by default nothing is hidden")
	}
}
