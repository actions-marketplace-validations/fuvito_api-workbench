package scenario_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/reporting"
	"github.com/fuvito/api-workbench/packages/core/scenario"
	"github.com/fuvito/api-workbench/packages/core/serialization"
)

// A number of a million or more is read as floating point from JSON, and was written as 1e+06
// (CS-RUN-050): requests sent it so, and a correct response failed a JSON scenario.
func TestLargeNumbersAreWrittenInFull(t *testing.T) {
	var mu sync.Mutex
	var uris, bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		mu.Lock()
		uris = append(uris, r.URL.RequestURI())
		bodies = append(bodies, r.PostForm.Encode())
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Size", "5000000")
		_, _ = w.Write([]byte(`{"n":1000000,"small":0.0000001}`))
	}))
	defer srv.Close()

	file := `{"schemaVersion":"1","title":"t","steps":[{"label":"a","request":{"schemaVersion":"1","method":"GET","url":"` + srv.URL + `"},"assertions":[
		{"type":"jsonpath","path":"$.n","operator":"eq","expected":1000000},
		{"type":"jsonpath","path":"$.small","operator":"eq","expected":0.0000001},
		{"type":"header","path":"X-Size","operator":"eq","expected":5000000},
		{"type":"jsonpath","path":"$.n","operator":"ne","expected":1000000}]}]}`
	sc, err := serialization.ParseScenarioFile([]byte(file), "s.json")
	if err != nil {
		t.Fatal(err)
	}
	result := scenario.New(executor.New(executor.Options{})).Run(context.Background(), sc, &domain.Environment{})
	got := result.Steps[0].Assertions
	if len(got) != 4 || !got[0].Passed || !got[1].Passed || !got[2].Passed {
		t.Errorf("equal values must pass: %+v", got)
	}
	// before, an "is not" assertion passed although the value was there
	if got[3].Passed {
		t.Error("ne 1000000 passed for 1000000")
	}
	if report := reporting.Text(result); strings.Contains(report, "e+0") {
		t.Errorf("the report:\n%s", report)
	}

	spec, err := openapi.ParseBytes([]byte(`openapi: 3.0.3
info: {title: n, version: '1'}
paths:
  /a/{id}:
    post:
      parameters:
        - {name: id, in: path, required: true, example: 1000000, schema: {type: integer}}
        - {name: q, in: query, required: true, example: 25000000, schema: {type: integer}}
        - {name: f, in: query, required: true, schema: {type: number, default: 0.0000001}}
        - {name: l, in: query, required: true, explode: false, schema: {type: array, items: {type: integer}}, example: [3000000, 4]}
      requestBody: {content: {application/x-www-form-urlencoded: {schema: {type: object, required: [n], properties: {n: {type: integer, example: 7000000}}}}}}
      responses: {'200': {description: ok}}
`), "yaml")
	if err != nil {
		t.Fatal(err)
	}
	requests, err := openapi.GenerateRequests(spec, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	req := requests[0].Request
	req.URL = strings.ReplaceAll(req.URL, "{{id}}", "1")
	if _, err := executor.New(executor.Options{}).Execute(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	sent := uris[len(uris)-1] + " " + bodies[len(bodies)-1]
	for _, want := range []string{"q=25000000", "f=0.0000001", "l=3000000%2C4", "n=7000000"} {
		if !strings.Contains(sent, want) {
			t.Errorf("%s is not in %s", want, sent)
		}
	}
}
