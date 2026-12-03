package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A report is also wanted about a spec that is not in the workspace, or too large for its list.
func TestSpecReportOnAPickedFileOrAnAddress(t *testing.T) {
	spec := "openapi: 3.0.3\ninfo: {title: other, version: '1'}\npaths:\n  /a:\n    get:\n      responses: {'200': {}}\n"
	large := spec + "# " + strings.Repeat("x", 12<<20) + "\n"
	served := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		served++
		if r.URL.Path != "/api.yaml" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(large))
	}))
	defer srv.Close()
	outside := filepath.Join(t.TempDir(), "api.yaml")
	if err := os.WriteFile(outside, []byte(large), 0o600); err != nil {
		t.Fatal(err)
	}
	// no workspace is needed for either
	svc := NewConformanceService(&WorkspaceService{ctx: context.Background()}, nil)

	if r := svc.SpecReport(SpecSourceIO{SpecPath: outside}); r.Error == "" {
		t.Fatal("a file that was not picked in the file dialog was read")
	}
	svc.pickFile = func() (string, error) { return outside, nil }
	picked := svc.PickSpecFile()
	if picked.Path != outside || picked.Error != "" {
		t.Fatalf("%+v", picked)
	}
	address := srv.URL + "/api.yaml?token=abc123secret"
	for _, source := range []SpecSourceIO{{SpecPath: outside}, {SpecPath: "  " + address + " "}} {
		r := svc.SpecReport(source)
		if r.Error != "" || r.Loads || r.Errors != 1 {
			t.Fatalf("%+v", r)
		}
		if strings.Contains(r.Source, "abc123secret") {
			t.Errorf("source %q", r.Source)
		}
		before := served
		page := svc.ExportSpecReport(source, "html")
		if page.Error != "" || !strings.Contains(page.Content, "CS-SPEC-006") || strings.Contains(page.Content, "abc123secret") {
			t.Errorf("%s", page.Error)
		}
		if served != before {
			t.Error("the download fetched the spec again: it must hold what is shown")
		}
	}
	if r := svc.SpecReport(SpecSourceIO{SpecPath: srv.URL + "/gone.yaml?token=abc123secret"}); !strings.Contains(r.Error, "404") || strings.Contains(r.Error, "abc123secret") {
		t.Errorf("%q", r.Error)
	}
}
