package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const smokeSpec = `openapi: 3.0.3
info: {title: Smoke Pets, version: "1"}
paths:
  /pets:
    get:
      tags: [Pets]
      responses: {'200': {description: ok, content: {application/json: {schema: {type: array, items: {type: object}}}}}}
    post:
      tags: [Pets]
      responses: {'201': {description: made}}
  /pets/{id}:
    get:
      tags: [Pets]
      parameters: [{name: id, in: path, required: true, schema: {type: string}}]
      responses: {'200': {description: ok}}
`

// From a spec to a first run of its smoke scenarios with two commands, sending only reads.
func TestInitSmoke_ThenRunAndValidate(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.URL.Path == "/openapi.yaml" {
			_, _ = w.Write([]byte(smokeSpec + "servers: [{url: \"/\"}]\n"))
			return
		}
		calls = append(calls, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()
	root := project(t, nil)

	out, err := exec(t, "init", "--smoke", "--spec", srv.URL+"/openapi.yaml", "--dry-run")
	if err != nil || !strings.Contains(out, "Would create:") {
		t.Fatalf("%v\n%s", err, out)
	}
	if entries, _ := os.ReadDir(root); len(entries) != 1 {
		t.Fatalf("a dry run wrote %v", entries)
	}
	// a fetched spec with a relative server gives the address
	out, err = exec(t, "init", "--smoke", "--spec", srv.URL+"/openapi.yaml")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{"scenarios/smoke/pets.yaml", "requests/smoke-pets/pets/get-pets.yaml", "specs/openapi.yaml",
		"Smoke scenarios: 1 of 3 operations", "needs a value for {{id}}:\n    GET /pets/{id}", "may change data:\n    POST /pets", "clrsig run scenarios/smoke"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if cfg := readFile(t, filepath.Join(root, "clrsig.yaml")); !strings.Contains(cfg, "baseUrl: "+srv.URL) {
		t.Errorf("clrsig.yaml:\n%s", cfg)
	}
	if out, err = exec(t, "validate", "--strict", "--env", "environments/local.yaml", "scenarios/smoke"); err != nil {
		t.Fatalf("validate --strict: %v\n%s", err, out)
	}
	if out, err = exec(t, "run", "scenarios/smoke"); err != nil || !strings.Contains(out, "PASSED") {
		t.Fatalf("run with no flags: %v\n%s", err, out)
	}
	mu.Lock()
	defer mu.Unlock()
	if strings.Join(calls, ",") != "GET /pets" {
		t.Errorf("sent %v", calls)
	}
}

func TestInitSmoke_WhatItRefuses(t *testing.T) {
	root := project(t, map[string]string{"openapi.yaml": smokeSpec})
	for want, args := range map[string][]string{
		"--smoke needs --spec":     {"init", "--smoke"},
		"give one with --base-url": {"init", "--smoke", "--spec", "openapi.yaml"},
		"spec file not found":      {"init", "--smoke", "--spec", "nothing.yaml"},
	} {
		if out, err := exec(t, args...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: %v\n%s, want %q", args, err, out, want)
		}
	}
	if entries, _ := os.ReadDir(root); len(entries) != 2 {
		t.Errorf("a refusal wrote something: %v", entries)
	}
}
