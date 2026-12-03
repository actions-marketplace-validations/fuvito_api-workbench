package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A baseline recorded from a server that is not there would accept "no response" from then on, and
// it replaced the good file.
func TestWriteBaselineRefusesWhenNothingAnswers(t *testing.T) {
	dir := t.TempDir()
	spec := filepath.Join(dir, "spec.yaml")
	if err := os.WriteFile(spec, []byte("openapi: 3.0.3\ninfo: {title: t, version: '1'}\npaths:\n  /a:\n    get:\n      responses: {'200': {description: ok}}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	file := filepath.Join(dir, "known.yaml")
	if err := os.WriteFile(file, []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec(t, "conform", "--base-url", dead.URL, "--write-baseline", file, spec)
	var xe *exitError
	if err == nil || errors.As(err, &xe) || !strings.Contains(err.Error(), "no baseline was written") {
		t.Errorf("want an error that exits 2: %v\n%s", err, out)
	}
	if got, _ := os.ReadFile(file); string(got) != "kept" {
		t.Errorf("the file was replaced: %s", got)
	}
}
