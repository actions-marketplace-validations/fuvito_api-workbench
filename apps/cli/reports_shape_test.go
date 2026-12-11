package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

// shapeOf reduces a JSON document to its shape: every key path with the JSON types seen there.
// Values are dropped, so a changed message never fails a shape test. Arrays are the union of
// their elements ("[]" in the path).
func shapeOf(t *testing.T, doc []byte, into map[string]map[string]bool) {
	t.Helper()
	var v any
	if err := json.Unmarshal(doc, &v); err != nil {
		t.Fatalf("a report must be valid JSON: %v\n%s", err, doc)
	}
	var walk func(path string, v any)
	add := func(path, typ string) {
		if into[path] == nil {
			into[path] = map[string]bool{}
		}
		into[path][typ] = true
	}
	walk = func(path string, v any) {
		switch x := v.(type) {
		case map[string]any:
			add(path, "object")
			for k, e := range x {
				walk(path+"."+k, e)
			}
		case []any:
			add(path, "array")
			for _, e := range x {
				walk(path+"[]", e)
			}
		case string:
			add(path, "string")
		case float64:
			add(path, "number")
		case bool:
			add(path, "boolean")
		case nil:
			add(path, "null")
		}
	}
	walk("$", v)
}

func shapeFile(into map[string]map[string]bool) map[string][]string {
	out := map[string][]string{}
	for path, types := range into {
		var list []string
		for ty := range types {
			list = append(list, ty)
		}
		sort.Strings(list)
		out[path] = list
	}
	return out
}

// runReport runs the real command tree and returns what the command wrote to stdout. The exit
// code is not checked here: failing fixtures are part of the shape.
func runReport(t *testing.T, args ...string) []byte {
	t.Helper()
	root := newRootCmd()
	out := &bytes.Buffer{}
	root.SetOut(out)
	root.SetErr(&bytes.Buffer{})
	root.SetArgs(args)
	_ = root.Execute()
	return out.Bytes()
}

func checkShape(t *testing.T, name string, docs ...[]byte) {
	t.Helper()
	into := map[string]map[string]bool{}
	for _, d := range docs {
		shapeOf(t, d, into)
	}
	compareSnapshot(t, filepath.Join("testdata", "reports", name+".shape.json"), shapeFile(into))
}

// slowServer answers after a few milliseconds so that a step's durationMs, which is left out
// when it rounds to zero, is present on every platform.
func slowServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(15 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok"}`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func failingServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(15 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(500)
		fmt.Fprint(w, `{"error":"boom"}`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// The shapes below are what 1.x scripts may rely on (docs/guides/cli/reference.md, "Stable in
// 1.x"). Adding a key updates the snapshot in a minor release; removing, renaming or retyping
// one is a breaking change.

func TestReportShape_Conform(t *testing.T) {
	spec := writeTempFile(t, "api.yaml", minimalSpec)
	checkShape(t, "conform",
		runReport(t, "conform", "--base-url", slowServer(t).URL, "--format", "json", spec),
		runReport(t, "conform", "--base-url", failingServer(t).URL, "--format", "json", spec))
}

func TestReportShape_ConformList(t *testing.T) {
	url, _ := hitCounter(t)
	spec := writeTempFile(t, "ph.yaml", placeholderSpec)
	checkShape(t, "conform-list",
		runReport(t, "conform", "--list", "--format", "json", "--base-url", url, spec),
		runReport(t, "conform", "--list", "--format", "json", "--base-url", url, "--var", "id=1", spec))
}

func TestReportShape_Run(t *testing.T) {
	checkShape(t, "run",
		runReport(t, "run", "--format", "json", writeTempFile(t, "s.yaml", scenarioExpecting("ok", slowServer(t).URL, 200))),
		runReport(t, "run", "--format", "json", writeTempFile(t, "s.yaml", scenarioExpecting("bad", slowServer(t).URL, 201))))
}

func TestReportShape_Validate(t *testing.T) {
	good := writeTempFile(t, "good.yaml", scenarioYAML("http://localhost"))
	bad := writeTempFile(t, "bad.yaml", "schemaVersion: \"1\"\ntitle: \"\"\nsteps: []\n")
	notYAML := writeTempFile(t, "broken.yaml", "a: [unclosed")
	checkShape(t, "validate",
		runReport(t, "validate", "--format", "json", good),
		runReport(t, "validate", "--format", "json", bad),
		runReport(t, "validate", "--format", "json", notYAML))
}

func TestReportShape_Diff(t *testing.T) {
	v1 := writeTempFile(t, "v1.yaml", specV1)
	v2 := writeTempFile(t, "v2.yaml", specV2)
	checkShape(t, "diff",
		runReport(t, "diff", "--format", "json", v1, v1),
		runReport(t, "diff", "--format", "json", v1, v2))
}

func TestReportShape_Impact(t *testing.T) {
	v1 := writeTempFile(t, "v1.yaml", specV1)
	v2 := writeTempFile(t, "v2.yaml", specV2)
	sc := writeTempFile(t, "sc.yaml", strings.Replace(scenarioYAML("http://localhost/users"), `"ping"`, `"users"`, 1))
	checkShape(t, "impact",
		runReport(t, "impact", "--format", "json", v1, v1),
		runReport(t, "impact", "--format", "json", v1, v2, sc))
}

func TestReportShape_Coverage(t *testing.T) {
	srv := slowServer(t)
	ws := t.TempDir()
	spec := writeTempFile(t, "api.yaml", minimalSpec)
	empty := runReport(t, "coverage", "list", "--format", "json", "--workspace", t.TempDir())
	sc := writeTempFile(t, "sc.yaml", scenarioYAML(srv.URL+"/ping"))
	runReport(t, "run", "--spec", spec, "--workspace", ws, sc)
	checkShape(t, "coverage-list", empty, runReport(t, "coverage", "list", "--format", "json", "--workspace", ws))
	gaps := writeTempFile(t, "gaps.yaml", qualityGapsSpec)
	wsGaps := t.TempDir()
	scGaps := writeTempFile(t, "gaps-sc.yaml", scenarioYAML(srv.URL+"/ping"))
	runReport(t, "run", "--spec", gaps, "--workspace", wsGaps, scGaps)
	checkShape(t, "coverage-quality",
		runReport(t, "coverage", "quality", "--format", "json", "--workspace", t.TempDir(), spec),
		runReport(t, "coverage", "quality", "--format", "json", "--workspace", ws, spec),
		runReport(t, "coverage", "quality", "--format", "json", "--workspace", wsGaps, gaps))
}

func TestReportShape_Generate(t *testing.T) {
	spec := writeTempFile(t, "api.yaml", minimalSpec)
	checkShape(t, "generate", runReport(t, "generate", "--dry-run", "--format", "json", spec))
}

func TestReportShape_Request(t *testing.T) {
	checkShape(t, "request",
		runReport(t, "request", "--format", "json", writeTempFile(t, "r.yaml", requestFileYAML(slowServer(t).URL))))
}

func TestReportShape_Import(t *testing.T) {
	src := writeTempFile(t, "insomnia.json", insomniaFixture)
	checkShape(t, "import",
		runReport(t, "import", "insomnia", src, "-o", filepath.Join(t.TempDir(), "r"), "--format", "json"),
		runReport(t, "import", "insomnia", src, "--dry-run", "--format", "json"))
}

func TestReportShape_BundleRun(t *testing.T) {
	good := strings.Replace(bundleFor(slowServer(t).URL), "expected: 404", "expected: 200", 1)
	bad := bundleFor(slowServer(t).URL)
	checkShape(t, "bundle-run",
		runReport(t, "bundle", "run", "--format", "json", writeTempFile(t, "b.yaml", good)),
		runReport(t, "bundle", "run", "--format", "json", writeTempFile(t, "b.yaml", bad)))
}

// qualityGapsSpec has a secured operation with a declared error that a plain run never
// exercises with credentials, and an operation no scenario calls, so every list of the
// quality report is filled in at least once.
const qualityGapsSpec = `openapi: "3.0.3"
info:
  title: "gaps-api"
  version: "1.0.0"
components:
  securitySchemes:
    key:
      type: apiKey
      in: header
      name: X-Key
paths:
  /ping:
    get:
      operationId: "getPing"
      security:
        - key: []
      responses:
        "200":
          description: "OK"
        "404":
          description: "Missing"
  /other:
    get:
      operationId: "getOther"
      responses:
        "200":
          description: "OK"
`

var topLevelKey = regexp.MustCompile(`^\$(?:\[\])?\.([^.\[]+)$`)

// stableFieldsTable is the table of "Stable in 1.x" in docs/guides/cli/reference.md, made from
// the shape files so the document cannot say something the tests do not hold.
func stableFieldsTable(t *testing.T) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("testdata", "reports", "*.shape.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no shape files: %v", err)
	}
	var b strings.Builder
	b.WriteString("| Report (`--format json`) | Top level | Fields (frozen) |\n|---|---|---|\n")
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var shape map[string][]string
		if err := json.Unmarshal([]byte(lf(raw)), &shape); err != nil {
			t.Fatal(err)
		}
		var keys []string
		for path := range shape {
			if m := topLevelKey.FindStringSubmatch(path); m != nil {
				keys = append(keys, "`"+m[1]+"`")
			}
		}
		sort.Strings(keys)
		kind := "object"
		if shape["$"][0] == "array" {
			kind = "array of objects"
		}
		name := strings.TrimSuffix(filepath.Base(f), ".shape.json")
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", strings.ReplaceAll(name, "-", " "), kind, strings.Join(keys, ", "))
	}
	return b.String()
}

func TestStableFieldsTableMatchesShapes(t *testing.T) {
	const start, end = "<!-- stable-fields:start -->\n", "<!-- stable-fields:end -->"
	path := filepath.Join("..", "..", "docs", "guides", "cli", "reference.md")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doc := lf(raw)
	i, j := strings.Index(doc, start), strings.Index(doc, end)
	if i < 0 || j < i {
		t.Fatalf("%s needs the markers %q and %q around the table of frozen report fields", path, strings.TrimSpace(start), end)
	}
	want := stableFieldsTable(t)
	if *updateSnapshots {
		if err := os.WriteFile(path, []byte(doc[:i+len(start)]+want+doc[j:]), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if got := doc[i+len(start) : j]; got != want {
		t.Errorf("the table of frozen report fields in reference.md is out of date; run go test -update, in apps/cli, and review the diff\n%s", lineDiff(got, want))
	}
}
