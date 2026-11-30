package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRequestCommandExplainsARetryAfter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	file := filepath.Join(t.TempDir(), "busy.yaml")
	definition := `schemaVersion: "1"
title: busy
method: GET
url: ` + srv.URL + "\n"
	if err := os.WriteFile(file, []byte(definition), 0o600); err != nil {
		t.Fatal(err)
	}
	for format, want := range map[string]string{"text": "to wait 30 seconds", "json": `"id": "CS-HINT-002"`} {
		out, _ := runGuide(t, "request", file, "--format", format)
		if !strings.Contains(out, want) {
			t.Errorf("%s:\n%s", format, out)
		}
	}
}
