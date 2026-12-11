package openapi_test

import (
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/openapi"
)

// GitHub's published spec has a number as the example of a string, and two pairs of paths that
// differ only in a parameter name. It was refused, so none of its scenarios ran.
const publishedFaults = `openapi: 3.0.3
info: {title: t, version: '1'}
paths:
  /files/{digest}:
    get:
      operationId: read
      parameters: [{name: digest, in: path, required: true, schema: {type: string}}]
      responses: {'200': {description: ok, content: {application/json: {schema: {$ref: '#/components/schemas/Runner'}}}}}
  /files/{id}:
    delete:
      operationId: remove
      parameters: [{name: id, in: path, required: true, schema: {type: integer}}]
      responses: {'200': {description: ok, content: {application/json: {schema: {type: object, required: [gone], properties: {gone: {type: boolean}}}}}}}
components:
  schemas:
    Runner: {type: object, required: [name], properties: {name: {type: string, example: 20.04}, link: {type: string, format: uri, default: ""}}}
`

func TestAPublishedSpecWithHarmlessFaultsLoads(t *testing.T) {
	spec, err := openapi.ParseBytes([]byte(publishedFaults), "yaml")
	if err != nil {
		t.Fatal(err)
	}
	if p := spec.IgnoredExampleProblem(); p == "" {
		t.Errorf("the example problem: %q", p)
	}
	found := map[string]bool{}
	for _, i := range spec.Lint() {
		found[i.Check] = true
	}
	if !found["CS-SPEC-003"] || !found["CS-SPEC-005"] {
		t.Errorf("lint reports both faults: %v", found)
	}
	// both operations are still checked; a second path that was never found would pass anything
	wrong := &domain.Response{StatusCode: 200, Body: []byte(`{}`), Headers: []domain.Header{{Name: "Content-Type", Value: "application/json"}}}
	for method, field := range map[string]string{"GET": "name", "DELETE": "gone"} {
		if !spec.HasOperation(method, "/files/7") {
			t.Errorf("%s is not found", method)
		}
		got := openapi.ValidateResponseByPath(spec, method, "/files/7", 200, wrong)
		if len(got) == 0 || !strings.Contains(got[0].Message, field) {
			t.Errorf("%s: %v", method, got)
		}
	}
	if got := openapi.ValidateRequest(spec, &domain.Request{Method: "DELETE", URL: "http://x/files/abc"}); len(got) == 0 {
		t.Error("the parameter of the second path is not checked")
	}
}

func TestOtherFaultsStillRefuseASpec(t *testing.T) {
	for name, c := range map[string][2]string{
		// the same method on both: nobody can say which operation a request is
		"ambiguous":  {"    delete:\n      operationId: remove", "    get:\n      operationId: remove"},
		"real fault": {"Runner: {type: object,", "Runner: {type: nonsense,"},
	} {
		if _, err := openapi.ParseBytes([]byte(strings.Replace(publishedFaults, c[0], c[1], 1)), "yaml"); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
