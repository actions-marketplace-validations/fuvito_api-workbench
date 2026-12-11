package startspec_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/application"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/projectconfig"
	"github.com/fuvito/api-workbench/packages/core/serialization"
	"github.com/fuvito/api-workbench/packages/core/startspec"
)

const shop = `openapi: 3.0.3
info: {title: Shop API, version: "2"}
servers:
  - url: https://{region}.shop.test/v1
    variables: {region: {default: eu}}
  - url: /relative
components:
  securitySchemes:
    bearer: {type: http, scheme: bearer}
paths:
  /items:
    get:
      tags: [Items]
      responses: {'200': {description: ok, content: {application/json: {schema: {type: array, items: {type: object}}}}}}
    post:
      tags: [Items]
      security: [{bearer: []}]
      responses: {'201': {description: made}}
  /items/{id}:
    get:
      tags: [Items]
      parameters: [{name: id, in: path, required: true, schema: {type: string}}]
      responses: {'200': {description: ok}}
  /other/items:
    get:
      tags: [Items]
      responses: {'200': {description: ok}}
`

func source() startspec.Source {
	return startspec.Source{Data: []byte(shop), Format: "yaml", Path: "/downloads/Shop Spec.yaml"}
}

func read(t *testing.T, folder, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(folder, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestInspectSaysWhatTheSpecHolds(t *testing.T) {
	info, err := startspec.Inspect(source())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Shop API" || info.Operations != 4 || info.Reads != 3 {
		t.Errorf("%+v", info)
	}
	// a server variable takes its default; a relative address needs the address the spec came from
	if !slices.Equal(info.Servers, []string{"https://eu.shop.test/v1"}) {
		t.Errorf("servers %v", info.Servers)
	}
	from := source()
	from.URL, from.Path = "https://specs.test/api/openapi.yaml", ""
	if info, _ = startspec.Inspect(from); !slices.Contains(info.Servers, "https://specs.test/relative") {
		t.Errorf("a relative server of a fetched spec: %v", info.Servers)
	}
}

// The acceptance of phase 1: in an empty folder, what is made lets a read-only conformance check run with
// nothing more to set up.
func TestAWorkspaceFromASpecCanBeCheckedReadOnlyAtOnce(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls = append(calls, r.Method+" "+r.URL.Path)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/items" {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	folder := filepath.Join(t.TempDir(), "shop")
	plan, err := startspec.Build(source(), startspec.Options{Server: srv.URL + "/"})
	if err != nil {
		t.Fatal(err)
	}
	preview, err := startspec.Apply(folder, plan, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(folder); !os.IsNotExist(err) {
		t.Fatal("a preview must write nothing")
	}
	made, err := startspec.Apply(folder, plan, false)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(preview.Created, made.Created) || len(made.Kept) != 0 {
		t.Errorf("preview %v, made %v, kept %v", preview.Created, made.Created, made.Kept)
	}
	for _, want := range []string{"clrsig.yaml", "environments/local.yaml", "environments/ci.yaml", "scenarios", "specs/shop-spec.yaml",
		"requests/shop-api/items/get-items.yaml", "requests/shop-api/items/post-items.yaml", "requests/shop-api/items/get-id.yaml", "requests/shop-api/items/get-items-2.yaml"} {
		if !slices.Contains(made.Created, want) {
			t.Errorf("not made: %s (made %v)", want, made.Created)
		}
	}
	if plan.Requests != 4 || read(t, folder, plan.Spec) != shop {
		t.Errorf("requests %d; the spec copy must be the document itself", plan.Requests)
	}
	var needs []string
	for _, v := range plan.Needed {
		needs = append(needs, v.Name)
	}
	if !slices.Contains(needs, "id") || !slices.Contains(needs, "token") || slices.Contains(needs, "baseUrl") {
		t.Errorf("needed %v", needs)
	}

	cfg, err := projectconfig.Load(filepath.Join(folder, "clrsig.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Spec != plan.Spec || cfg.BaseURL != srv.URL || cfg.Environment != "environments/local.yaml" || cfg.Conform == nil || cfg.Conform.ReadOnly == nil || !*cfg.Conform.ReadOnly {
		t.Errorf("project file: %+v", cfg)
	}
	env, err := serialization.ParseEnvironmentFile([]byte(read(t, folder, cfg.Environment)), "local.yaml")
	if err != nil {
		t.Fatal(err)
	}
	spec, err := openapi.ParseBytes([]byte(read(t, folder, cfg.Spec)), "yaml")
	if err != nil {
		t.Fatal(err)
	}
	out := application.RunConformance(context.Background(), application.ConformInput{Exec: executor.New(executor.Options{}), Spec: spec, BaseURL: cfg.BaseURL, Env: env, ReadOnly: true})
	passed := 0
	for _, op := range out.Result.Operations {
		if !op.Skipped && op.Blocked == "" && op.Error == "" && len(op.Violations) == 0 && len(op.RequestViolations) == 0 {
			passed++
		}
	}
	if passed != 2 {
		t.Errorf("the two reads that need nothing should pass: %+v", out.Result.Operations)
	}
	mu.Lock()
	defer mu.Unlock()
	if slices.ContainsFunc(calls, func(c string) bool { return !strings.HasPrefix(c, "GET ") }) || len(calls) != 2 {
		t.Errorf("sent %v", calls)
	}
	// a request file uses the environment's address
	req, err := serialization.ParseRequestFile([]byte(read(t, folder, "requests/shop-api/items/get-items.yaml")), "get-items.yaml")
	if err != nil || req.URL != "{{baseUrl}}/items" {
		t.Errorf("request %+v %v", req, err)
	}
}

func TestNothingThatIsThereIsReplaced(t *testing.T) {
	folder := t.TempDir()
	mine := "schemaVersion: \"1\"\n# mine\n"
	if err := os.MkdirAll(filepath.Join(folder, "environments"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"clrsig.yml", "environments/local.yaml"} {
		if err := os.WriteFile(filepath.Join(folder, filepath.FromSlash(name)), []byte(mine), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	plan, err := startspec.Build(source(), startspec.Options{Server: "http://localhost:8080"})
	if err != nil {
		t.Fatal(err)
	}
	out, err := startspec.Apply(folder, plan, false)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(out.Kept, "clrsig.yaml") || !slices.Contains(out.Kept, "environments/local.yaml") {
		t.Errorf("kept %v", out.Kept)
	}
	if read(t, folder, "clrsig.yml") != mine || read(t, folder, "environments/local.yaml") != mine {
		t.Error("a file was changed")
	}
	if _, err := os.Stat(filepath.Join(folder, "clrsig.yaml")); !os.IsNotExist(err) {
		t.Error("a second project file was made")
	}
	again, err := startspec.Apply(folder, plan, false)
	if err != nil || len(again.Created) != 0 {
		t.Errorf("a second time makes nothing: %v %v", again.Created, err)
	}
}

func TestWhatIsRefused(t *testing.T) {
	for name, server := range map[string]string{
		"empty": "", "no scheme": "shop.test", "another scheme": "ftp://shop.test", "a variable": "https://{region}.test",
		"a password": "https://user:secret@shop.test", "a line break": "http://shop.test\nevil: 1",
	} {
		if _, err := startspec.Build(source(), startspec.Options{Server: server}); err == nil {
			t.Errorf("%s: %q should be refused", name, server)
		} else if strings.Contains(err.Error(), "user:secret") {
			t.Errorf("the refusal repeats the password: %v", err)
		}
	}
	swagger := startspec.Source{Data: []byte("swagger: \"2.0\"\ninfo: {title: Old, version: '1'}\npaths: {}\n"), Format: "yaml"}
	if _, err := startspec.Inspect(swagger); err == nil || !strings.Contains(err.Error(), "Import OpenAPI") {
		t.Errorf("Swagger 2.0: %v", err)
	}
	if _, err := startspec.Inspect(startspec.Source{Data: []byte("hello"), Format: "yaml"}); err == nil {
		t.Error("not a spec")
	}
	plan, err := startspec.Build(source(), startspec.Options{Server: "http://localhost:1"})
	if err != nil {
		t.Fatal(err)
	}
	for _, folder := range []string{"", "relative/folder"} {
		if _, err := startspec.Apply(folder, plan, false); err == nil {
			t.Errorf("folder %q", folder)
		}
	}
}

// A token is often in the query of a spec's address: it must not be written into a file.
func TestTheSpecsAddressIsWrittenWithoutCredentials(t *testing.T) {
	src := source()
	src.Path, src.URL = "", "https://me:pw@specs.test/shop/openapi.json?token=abc123#x"
	plan, err := startspec.Build(src, startspec.Options{Server: "http://localhost:8080"})
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	if _, err := startspec.Apply(folder, plan, false); err != nil {
		t.Fatal(err)
	}
	project := read(t, folder, "clrsig.yaml")
	if !strings.Contains(project, "fetched from https://specs.test/shop/openapi.json") || strings.Contains(project, "abc123") || strings.Contains(project, "pw@") {
		t.Errorf("%s", project)
	}
	if plan.Spec != "specs/openapi.yaml" {
		t.Errorf("named after the address: %s", plan.Spec)
	}
}

// Titles, tags and paths come from the spec: none may lead a file out of the folder.
func TestAHostileSpecCannotWriteOutsideTheFolder(t *testing.T) {
	hostile := "openapi: 3.0.0\ninfo: {title: '../../..', version: '1'}\npaths:\n  /..%2f..:\n    get:\n      tags: ['..\\..\\up']\n      operationId: '../../x'\n      responses: {'200': {description: ok}}\n  /a/..:\n    get:\n      responses: {'200': {description: ok}}\n"
	plan, err := startspec.Build(startspec.Source{Data: []byte(hostile), Format: "yaml", Path: "..\\..\\evil.yaml"}, startspec.Options{Server: "http://localhost:8080", Smoke: true})
	if err != nil {
		t.Skipf("the parser refused the spec: %v", err)
	}
	base := t.TempDir()
	folder := filepath.Join(base, "ws")
	if _, err := startspec.Apply(folder, plan, false); err != nil {
		t.Fatalf("every name should have been made safe: %v", err)
	}
	entries, _ := os.ReadDir(base)
	if len(entries) != 1 {
		t.Errorf("something was written beside the workspace: %v", entries)
	}
}

// Every spec the project ships becomes a workspace whose files all read back.
func TestTheShippedSpecs(t *testing.T) {
	for _, path := range []string{"../../../apps/desktop/wails/help/demo-openapi.yaml", "../../../apps/desktop/wails/help/conformance-openapi.yaml", "../../../examples/server/openapi.yaml", "../../../docs/guides/cli/files/strict-openapi.yaml"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		plan, err := startspec.Build(startspec.Source{Data: data, Format: "yaml", Path: path}, startspec.Options{Server: "http://localhost:8080", Smoke: true})
		if err != nil {
			t.Errorf("%s: %v", path, err)
			continue
		}
		folder := t.TempDir()
		out, err := startspec.Apply(folder, plan, false)
		if err != nil || len(out.Kept) != 0 || plan.Requests == 0 {
			t.Errorf("%s: requests %d, kept %v, %v", path, plan.Requests, out.Kept, err)
			continue
		}
		if _, err := projectconfig.Load(filepath.Join(folder, "clrsig.yaml")); err != nil {
			t.Errorf("%s: project file: %v", path, err)
		}
		for _, name := range out.Created {
			if strings.HasPrefix(name, "environments/") {
				if _, err := serialization.ParseEnvironmentFile([]byte(read(t, folder, name)), name); err != nil {
					t.Errorf("%s: %s: %v", path, name, err)
				}
			}
			if strings.HasPrefix(name, "requests/") {
				if _, err := serialization.ParseRequestFile([]byte(read(t, folder, name)), name); err != nil {
					t.Errorf("%s: %s: %v", path, name, err)
				}
			}
		}
	}
}

// The address copied from a browser on GitHub is a page about the file: the refusal gives the file's own.
func TestAGitHubPageAddressIsAnsweredWithTheFilesAddress(t *testing.T) {
	src := startspec.Source{Data: []byte("<!DOCTYPE html>\n<html></html>"), Format: "json", URL: "https://github.com/go-api-libs/freepublicapis/blob/main/api/openapi.json"}
	for _, err := range []error{second(startspec.Inspect(src)), second(startspec.Build(src, startspec.Options{Server: "http://localhost:1"}))} {
		if err == nil || !strings.Contains(err.Error(), "https://raw.githubusercontent.com/go-api-libs/freepublicapis/main/api/openapi.json") {
			t.Errorf("%v", err)
		}
	}
	src.URL = "https://docs.example.com/openapi"
	if _, err := startspec.Inspect(src); !errors.Is(err, openapi.ErrWebPage) {
		t.Errorf("%v", err)
	}
}

func second[T any](_ T, err error) error { return err }
