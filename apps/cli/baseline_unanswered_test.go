package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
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

// One operation that does not answer: the baseline is recorded, the warning names it, and what the
// file already held for it stays.
func TestWriteBaselineKeepsWhatDidNotAnswer(t *testing.T) {
	var hang atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" && hang.Load() {
			panic(http.ErrAbortHandler)
		}
		if r.URL.Path == "/slow" {
			w.WriteHeader(500)
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	spec := filepath.Join(dir, "spec.yaml")
	if err := os.WriteFile(spec, []byte("openapi: 3.0.3\ninfo: {title: t, version: '1'}\npaths:\n  /a:\n    get:\n      responses: {'200': {description: ok}}\n  /slow:\n    get:\n      responses: {'200': {description: ok}}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "known.yaml")
	if out, err := exec(t, "conform", "--base-url", srv.URL, "--write-baseline", file, spec); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	hang.Store(true)
	out, err := exec(t, "conform", "--base-url", srv.URL, "--write-baseline", file, spec)
	if err != nil || !strings.Contains(out, "Warning: No answer from: GET /slow") || !strings.Contains(out, "1 earlier entry") {
		t.Fatalf("%v\n%s", err, out)
	}
	data, _ := os.ReadFile(file)
	for _, want := range []string{"CS-RUN-003", "CS-RESP-"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("%s is not in the file:\n%s", want, data)
		}
	}
}
