package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const startSpec = `openapi: 3.0.3
info: {title: Pets, version: "1"}
servers: [{url: "http://localhost:9"}]
paths:
  /pets/{id}:
    get:
      parameters: [{name: id, in: path, required: true, schema: {type: string}}]
      responses: {'200': {description: ok}}
`

func TestStartFromASpecFile(t *testing.T) {
	isolateHome(t)
	spec := filepath.Join(t.TempDir(), "pets.yaml")
	if err := os.WriteFile(spec, []byte(startSpec), 0o600); err != nil {
		t.Fatal(err)
	}
	ws := NewWorkspaceService()
	svc := NewSpecStartService(ws)
	info := svc.Inspect(spec)
	if info.Error != "" || info.Title != "Pets" || info.Operations != 1 || info.Reads != 1 || !slices.Equal(info.Servers, []string{"http://localhost:9"}) {
		t.Fatalf("%+v", info)
	}
	folder := filepath.Join(t.TempDir(), "pets")
	input := SpecStartInputIO{Source: spec, Folder: folder, Server: info.Servers[0]}
	preview := svc.Preview(input)
	if preview.Error != "" || preview.Requests != 1 || len(preview.Needed) != 1 || preview.Needed[0].Name != "id" {
		t.Fatalf("%+v", preview)
	}
	if _, err := os.Stat(folder); !os.IsNotExist(err) {
		t.Fatal("the preview wrote something")
	}
	made := svc.Create(input)
	if made.Error != "" || !slices.Equal(made.Created, preview.Created) {
		t.Fatalf("%+v", made)
	}
	// opening the folder afterwards, as the page does, uses the local environment and finds the spec
	if _, err := ws.OpenWorkspaceByPath(folder); err != nil {
		t.Fatal(err)
	}
	if env := ws.GetActiveEnvironment(); env == nil || filepath.Base(env.Path) != "local.yaml" {
		t.Errorf("active environment: %+v", env)
	}
	context := NewConformanceService(ws, NewSettingsService()).GetConformContext()
	if !slices.ContainsFunc(context.Specs, func(f CliFileIO) bool { return f.Label == "specs/pets.yaml" }) {
		t.Errorf("Check Conformance should offer the spec: %+v", context.Specs)
	}
	if d := context.ProjectDefaults; !d.Found || d.Note != "" || !strings.HasSuffix(filepath.ToSlash(d.SpecPath), "specs/pets.yaml") || !strings.HasSuffix(filepath.ToSlash(d.EnvironmentPath), "local.yaml") || d.BaseURL != "http://localhost:9" {
		t.Errorf("project defaults: %+v", d)
	}
}

func TestStartFromASpecAddressAndWhatGoesWrong(t *testing.T) {
	isolateHome(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/openapi.yaml":
			_, _ = w.Write([]byte(startSpec))
		case "/big":
			_, _ = w.Write(make([]byte, maxSpecBytes+1))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	svc := NewSpecStartService(NewWorkspaceService())
	if info := svc.Inspect(srv.URL + "/openapi.yaml"); info.Error != "" || info.Title != "Pets" {
		t.Errorf("%+v", info)
	}
	for source, want := range map[string]string{
		"": "choose a spec", srv.URL + "/gone": "answered 404", srv.URL + "/big": "larger than",
		filepath.Join(t.TempDir(), "no.yaml"): "spec file not found", t.TempDir(): "is not a file",
	} {
		if info := svc.Inspect(source); !strings.Contains(info.Error, want) {
			t.Errorf("%q: %q, want %q", source, info.Error, want)
		}
	}
	file := filepath.Join(t.TempDir(), "taken")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for folder, want := range map[string]string{"": "choose a folder", file: "is a file", "relative": "not a full folder path"} {
		got := svc.Create(SpecStartInputIO{Source: srv.URL + "/openapi.yaml", Folder: folder, Server: "http://localhost:9"})
		if !strings.Contains(got.Error, want) || got.Created == nil || got.Needed == nil {
			t.Errorf("folder %q: %+v", folder, got)
		}
	}
}
