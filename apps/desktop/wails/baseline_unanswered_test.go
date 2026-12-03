package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Record as baseline follows the rule of --write-baseline: a run nothing answered records nothing.
func TestRecordBaselineRefusesWhenNothingAnswered(t *testing.T) {
	svc := newTestConformanceService(t)
	ws := testWorkspaceDir(t)
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	if r := svc.RunConformance(ConformRunInput{SpecPath: conformanceSpecFile(t), BaseURL: dead.URL, EnvPath: conformanceEnvFile(t)}); r.Error != "" {
		t.Fatal(r.Error)
	}
	path := filepath.Join(ws, "conform-baseline.yaml")
	if err := os.WriteFile(path, []byte("kept"), 0600); err != nil {
		t.Fatal(err)
	}
	if r := svc.RecordConformBaseline(path); !strings.Contains(r.Error, "no operation got an answer") {
		t.Errorf("%+v", r)
	}
	if got, _ := os.ReadFile(path); string(got) != "kept" {
		t.Errorf("the file was replaced: %s", got)
	}
}
