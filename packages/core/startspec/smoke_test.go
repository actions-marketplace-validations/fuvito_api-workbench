package startspec_test

import (
	"context"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/scenario"
	"github.com/fuvito/api-workbench/packages/core/serialization"
	"github.com/fuvito/api-workbench/packages/core/startspec"
)

const pets = `openapi: 3.0.3
info: {title: Pets, version: "1"}
servers: [{url: "https://pets.test/v1"}]
components:
  securitySchemes:
    bearer: {type: http, scheme: bearer}
paths:
  /pets:
    get:
      tags: [Pets]
      parameters: [{name: limit, in: query, required: true, schema: {type: integer, default: 5}}]
      responses:
        '200': {description: ok, content: {application/json: {schema: {type: array, items: {type: object, required: [name], properties: {name: {type: string}}}}}}}
    head:
      tags: [Pets]
      responses: {'200': {description: ok}}
    post:
      tags: [Pets]
      responses: {'201': {description: made}}
    delete:
      responses: {'204': {description: gone}}
  /pets/{petId}:
    get:
      tags: [Pets]
      parameters: [{name: petId, in: path, required: true, example: "a b", schema: {type: string}}]
      responses: {'200': {description: ok}, '206': {description: part}}
  /owners/{ownerId}:
    get:
      tags: [Owners]
      parameters: [{name: ownerId, in: path, required: true, schema: {type: string}}]
      responses: {'200': {description: ok}}
  /me:
    get:
      security: [{bearer: []}]
      responses: {2XX: {description: ok}}
  /errors:
    get:
      responses: {default: {description: whatever}}
  /report:
    get:
      requestBody: {required: true, content: {application/json: {schema: {type: object}}}}
      responses: {'200': {description: ok}}
  /files/{name}:
    get:
      parameters: [{name: name, in: path, required: true, example: "../admin", schema: {type: string}}]
      responses: {'200': {description: ok}}
  /search:
    get:
      parameters: [{name: q, in: query, required: true, example: "{{token}}", schema: {type: string}}]
      responses: {'200': {description: ok}}
  /things/{thing}:
    get:
      parameters: [{name: thing, in: path, required: true, example: special, schema: {type: string}}]
      responses: {'200': {description: ok}}
  /things/special:
    get:
      responses: {'200': {description: ok}}
`

func petSource() startspec.Source {
	return startspec.Source{Data: []byte(pets), Format: "yaml", Path: "pets.yaml"}
}

func reasons(plan startspec.Plan) map[string]string {
	out := map[string]string{}
	for _, l := range plan.LeftOut {
		out[l.Operation] = l.Reason
	}
	return out
}

// runSmoke runs every smoke scenario of the folder as clrsig run would.
func runSmoke(t *testing.T, folder string, plan startspec.Plan) []scenario.StepResult {
	t.Helper()
	spec, err := openapi.ParseBytes([]byte(read(t, folder, plan.Spec)), "yaml")
	if err != nil {
		t.Fatal(err)
	}
	env, err := serialization.ParseEnvironmentFile([]byte(read(t, folder, "environments/local.yaml")), "local.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var steps []scenario.StepResult
	for _, name := range plan.Scenarios {
		sc, err := serialization.ParseScenarioFile([]byte(read(t, folder, name)), name)
		if err != nil {
			t.Fatal(err)
		}
		dir := filepath.Dir(filepath.Join(folder, filepath.FromSlash(name)))
		if issues := scenario.Validate(sc, dir); len(issues) != 0 {
			t.Errorf("%s: %v", name, issues)
		}
		if issues := scenario.Lint(sc, scenario.LintOptions{Env: env}); len(issues) != 0 {
			t.Errorf("%s: %v", name, issues)
		}
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(sc.SpecFile))); err != nil {
			t.Errorf("%s: specFile %s does not lead to the spec: %v", name, sc.SpecFile, err)
		}
		result := scenario.NewWithSpec(executor.New(executor.Options{}), spec).Run(context.Background(), sc, env)
		steps = append(steps, result.Steps...)
	}
	return steps
}

func TestSmokeScenariosSendOnlySafeReadsAndCheckThemAgainstTheSpec(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls = append(calls, r.Method+" "+r.URL.RequestURI())
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/pets":
			_, _ = w.Write([]byte(`[{"name":"Rex"}]`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer srv.Close()

	folder := t.TempDir()
	plan, err := startspec.Build(petSource(), startspec.Options{Server: srv.URL + "/v1", Smoke: true, Folder: folder})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := startspec.Apply(folder, plan, false); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(plan.Scenarios, []string{"scenarios/smoke/pets.yaml", "scenarios/smoke/other.yaml"}) || plan.SmokeSteps != 4 {
		t.Errorf("%v, %d steps", plan.Scenarios, plan.SmokeSteps)
	}
	why := reasons(plan)
	for operation, want := range map[string]string{
		"POST /pets": "may change data", "DELETE /pets": "may change data", "GET /owners/{ownerId}": "needs a value for {{ownerId}}",
		"GET /me": "needs sign-in: no value for {{token}}", "GET /errors": "no 2xx response", "GET /report": "needs a request body",
		"GET /files/{name}": "cannot be put into a path", "GET /search": "looks like a variable", "GET /things/{thing}": "could not be matched",
	} {
		if !strings.Contains(why[operation], want) {
			t.Errorf("%s: %q, want %q", operation, why[operation], want)
		}
	}
	if len(plan.LeftOut)+plan.SmokeSteps != 13 {
		t.Errorf("every operation is a step or is explained: %d + %d", plan.SmokeSteps, len(plan.LeftOut))
	}
	for _, sr := range runSmoke(t, folder, plan) {
		if !sr.Passed || sr.Spec.State != scenario.SpecMatched {
			t.Errorf("%s: passed %v, spec %q %s, %s %+v", sr.Label, sr.Passed, sr.Spec.State, sr.Spec.Reason, sr.Error, sr.Assertions)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	slices.Sort(calls)
	want := []string{"GET /v1/pets/a%20b", "GET /v1/pets?limit=5", "GET /v1/things/special", "HEAD /v1/pets"}
	if !slices.Equal(calls, want) {
		t.Errorf("sent %v, want %v", calls, want)
	}
}

func TestASmokeStepFailsWhenTheResponseBreaksTheSpec(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"nom":"Rex"}]`))
	}))
	defer srv.Close()
	folder := t.TempDir()
	plan, err := startspec.Build(petSource(), startspec.Options{Server: srv.URL, Smoke: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := startspec.Apply(folder, plan, false); err != nil {
		t.Fatal(err)
	}
	for _, sr := range runSmoke(t, folder, plan) {
		if sr.Label == "GET /pets" && sr.Passed {
			t.Error("a response without the required name passed")
		}
	}
}

// A secured read and one with an id get a step once the folder's environment has the values.
func TestValuesAlreadyInTheFoldersEnvironmentAreUsed(t *testing.T) {
	folder := t.TempDir()
	env := "schemaVersion: \"1\"\nname: Local\nvariables:\n  - name: baseUrl\n    value: http://localhost:8080\n  - name: token\n    value: abc-secret\n    secret: true\n  - name: ownerId\n    value: \"7\"\n"
	if err := os.MkdirAll(filepath.Join(folder, "environments"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "environments", "local.yaml"), []byte(env), 0o600); err != nil {
		t.Fatal(err)
	}
	plan, err := startspec.Build(petSource(), startspec.Options{Server: "http://localhost:8080", Smoke: true, Folder: folder})
	if err != nil {
		t.Fatal(err)
	}
	why := reasons(plan)
	if why["GET /me"] != "" || why["GET /owners/{ownerId}"] != "" {
		t.Errorf("%v", why)
	}
	for _, e := range plan.Entries {
		if strings.Contains(e.Content, "abc-secret") && e.Path != "environments/local.yaml" {
			t.Errorf("the token is written into %s", e.Path)
		}
		if e.Path == "scenarios/smoke/other.yaml" && !strings.Contains(e.Content, "^(2[0-9][0-9])$") {
			t.Errorf("a 2XX response: %s", e.Content)
		}
	}
}

func TestNoSmokeScenariosUnlessAskedAndNoneWhenNothingIsSafe(t *testing.T) {
	plan, err := startspec.Build(petSource(), startspec.Options{Server: "http://localhost:8080"})
	if err != nil || len(plan.Scenarios) != 0 || len(plan.LeftOut) != 0 {
		t.Errorf("%v %v", plan.Scenarios, err)
	}
	writes := startspec.Source{Data: []byte("openapi: 3.0.0\ninfo: {title: W, version: '1'}\npaths:\n  /a:\n    post:\n      responses: {'200': {description: ok}}\n"), Format: "yaml"}
	plan, err = startspec.Build(writes, startspec.Options{Server: "http://localhost:8080", Smoke: true})
	if err != nil || len(plan.Scenarios) != 0 || len(plan.LeftOut) != 1 {
		t.Errorf("%v %v %v", plan.Scenarios, plan.LeftOut, err)
	}
	// the empty scenarios folder is still made
	folder := t.TempDir()
	out, err := startspec.Apply(folder, plan, false)
	if err != nil || !slices.Contains(out.Created, "scenarios") {
		t.Errorf("%v %v", out.Created, err)
	}
}

// Over every shipped spec: no write can be generated, and every scenario reads back and validates.
func TestSmokeScenariosOfTheShippedSpecs(t *testing.T) {
	for _, path := range []string{"../../../apps/desktop/wails/help/demo-openapi.yaml", "../../../apps/desktop/wails/help/conformance-openapi.yaml", "../../../examples/server/openapi.yaml", "../../../docs/guides/cli/files/strict-openapi.yaml"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		folder := t.TempDir()
		plan, err := startspec.Build(startspec.Source{Data: data, Format: "yaml", Path: path}, startspec.Options{Server: "http://localhost:8080", Smoke: true})
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if _, err := startspec.Apply(folder, plan, false); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		steps := 0
		err = filepath.WalkDir(folder, func(file string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.Contains(filepath.ToSlash(file), "scenarios/smoke/") {
				return err
			}
			content, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			sc, err := serialization.ParseScenarioFile(content, file)
			if err != nil {
				return err
			}
			if issues := scenario.Validate(sc, filepath.Dir(file)); len(issues) != 0 {
				t.Errorf("%s: %v", file, issues)
			}
			for _, step := range sc.Steps {
				steps++
				if m := step.Request.Method; m != "GET" && m != "HEAD" {
					t.Errorf("%s: %s %s", file, m, step.Label)
				}
				if len(step.Assertions) == 0 || step.Request.Body != nil {
					t.Errorf("%s: %s: assertions %d, body %v", file, step.Label, len(step.Assertions), step.Request.Body)
				}
			}
			return nil
		})
		if err != nil || steps != plan.SmokeSteps {
			t.Errorf("%s: %d steps on disk, %d planned, %v", path, steps, plan.SmokeSteps, err)
		}
		t.Logf("%s: %d steps, %d left out", path, plan.SmokeSteps, len(plan.LeftOut))
	}
}
