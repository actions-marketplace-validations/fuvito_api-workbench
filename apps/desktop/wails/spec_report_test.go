package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSpecReportInTheApp(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	text := "openapi: 3.0.3\ninfo: {title: t, version: '1'}\npaths:\n  /a:\n    get:\n      responses: {'200': {}}\ncomponents:\n  schemas:\n"
	for i := 0; i < maxSpecItems+5; i++ {
		text += "    S" + strings.Repeat("x", i) + ": {type: string, default: 4}\n"
	}
	spec := write("api.yaml", text)
	scenario := write("s.yaml", "schemaVersion: \"1\"\ntitle: t\nspecFile: api.yaml\nsteps:\n  - label: a\n    request: {schemaVersion: \"1\", method: GET, url: \"http://localhost:1\"}\n")
	ws := &WorkspaceService{ctx: context.Background(), workspacePath: dir}
	svc := NewConformanceService(ws, nil)

	for _, source := range []SpecSourceIO{{SpecPath: spec}, {ScenarioPath: scenario}} {
		r := svc.SpecReport(source)
		if r.Error != "" || r.Loads || r.Errors != 1 || r.Warnings < maxSpecItems+5 || len(r.Groups) < 2 || r.Groups[0].Check != "CS-SPEC-006" {
			t.Fatalf("%+v: %+v", source, r)
		}
		for _, g := range r.Groups {
			if len(g.Items) > maxSpecItems || g.Title == "" {
				t.Errorf("%s: %d items, title %q", g.Check, len(g.Items), g.Title)
			}
		}
		page := svc.ExportSpecReport(source, "markdown")
		if page.Error != "" || !strings.Contains(page.Content, "S"+strings.Repeat("x", maxSpecItems+4)) {
			t.Errorf("the download holds every finding: %s", page.Error)
		}
	}
	outside := filepath.Join(t.TempDir(), "o.yaml")
	for _, source := range []SpecSourceIO{{SpecPath: outside}, {ScenarioPath: outside}, {}} {
		if r := svc.SpecReport(source); r.Error == "" {
			t.Errorf("%+v was read", source)
		}
	}
	if r := svc.ExportSpecReport(SpecSourceIO{SpecPath: spec}, "pdf"); r.Error == "" {
		t.Error("pdf")
	}
}
