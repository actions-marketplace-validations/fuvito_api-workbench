package openapi_test

import (
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/openapi"
)

const faultySpec = `openapi: 3.0.3
info: {title: faulty, version: "1"}
paths:
  /a/{id}:
    get:
      operationId: x
      parameters:
        - {name: q, in: query, schema: {type: integer, default: abc}}
      responses: {"200": {description: ok}}
  /b:
    get:
      operationId: x
      responses:
        "200":
          content:
            application/json: {schema: {type: string}}
components:
  schemas:
    S:
      type: object
      required: [gone]
      properties:
        m: {type: string, format: uri, default: ""}
    T: {type: string, example: 4}
`

func find(t *testing.T, r openapi.Report, check, text string) openapi.SpecIssue {
	t.Helper()
	for _, i := range r.Issues {
		if i.Check == check && strings.Contains(i.What, text) {
			return i
		}
	}
	t.Errorf("no %s with %q in %+v", check, text, r.Issues)
	return openapi.SpecIssue{}
}

// A refused spec says everything in one run, not only the first fault.
func TestInspectListsEveryFaultOfARefusedSpec(t *testing.T) {
	r := openapi.Inspect([]byte(faultySpec), "yaml")
	if r.Loads || r.LoadError == nil {
		t.Fatalf("it breaks the OpenAPI rules: %+v", r)
	}
	for _, want := range []string{"must define exactly all path parameters", "description of the response is required", `same operation id "x"`} {
		i := find(t, r, "CS-SPEC-006", want)
		if i.Severity != openapi.SpecError || i.Line == 0 {
			t.Errorf("%s: an error with a line: %+v", want, i)
		}
	}
	// the faults that alone would not refuse it are listed too, each of them, as warnings
	for _, want := range []string{`parameter "q"`, `schema "S"`, `schema "T"`} {
		if i := find(t, r, "CS-SPEC-003", want); i.Severity != openapi.SpecWarning {
			t.Errorf("%s: %+v", want, i)
		}
	}
	if i := find(t, r, "CS-SPEC-003", `schema "T"`); i.Line != 24 {
		t.Errorf("line of schema T: %d", i.Line)
	}
	if i := find(t, r, "CS-SPEC-003", `parameter "q"`); i.Line != 5 || i.Operation != "GET /a/{id}" {
		t.Errorf("the operation of parameter q: %+v", i)
	}
	// and what lint finds in a spec that loads
	find(t, r, "CS-SPEC-002", `"gone"`)
}

func TestInspectOfASpecThatLoads(t *testing.T) {
	r := openapi.Inspect([]byte(`{"openapi":"3.0.3","info":{"title":"ok","version":"2"},"paths":{"/a":{"get":{"responses":{"200":{"description":"ok"}}}}},
"components":{"schemas":{"A":{"type":"string","default":1},"B":{"type":"integer","example":"x"}}}}`), "json")
	if !r.Loads || r.LoadError != nil || r.Title != "ok" || r.Version != "2" {
		t.Fatalf("%+v", r)
	}
	n := 0
	for _, i := range r.Issues {
		if i.Check == "CS-SPEC-003" {
			n++
		}
		if i.Severity == openapi.SpecError {
			t.Errorf("a spec that loads and breaks nothing has no error: %+v", i)
		}
	}
	if n != 2 {
		t.Errorf("each wrong example and default is named, got %d: %+v", n, r.Issues)
	}
	find(t, r, "CS-SPEC-001", "GET /a")
}

func TestInspectOfWhatCannotBeRead(t *testing.T) {
	for name, c := range map[string]struct{ text, check string }{
		"not YAML":     {"openapi: 3.0.3\ninfo: [", "CS-SPEC-006"},
		"a web page":   {"<!DOCTYPE html><html></html>", "CS-SPEC-004"},
		"external ref": {"openapi: 3.0.3\ninfo: {title: t, version: '1'}\npaths:\n  /a:\n    $ref: other.yaml#/a\n", "CS-SPEC-006"},
		"empty object": {"{}", "CS-SPEC-006"},
	} {
		r := openapi.Inspect([]byte(c.text), "yaml")
		if r.Loads || len(r.Issues) == 0 || r.Issues[0].Check != c.check {
			t.Errorf("%s: %+v", name, r)
		}
	}
}
