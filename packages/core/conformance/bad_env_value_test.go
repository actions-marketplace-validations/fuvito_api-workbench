package conformance_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/conformance"
	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/openapi"
)

const badValueSpec = `openapi: 3.0.3
info: {title: t, version: "1"}
paths:
  /a:
    get:
      responses: {"200": {description: ok}}
  /items/{itemId}:
    get:
      parameters: [{name: itemId, in: path, required: true, schema: {type: string}}]
      responses: {"200": {description: ok}, "400": {description: bad}}
  /orders/{orderId}:
    get:
      parameters: [{name: orderId, in: path, required: true, schema: {type: string}}]
      responses: {"200": {description: ok}}
`

// An environment value whose function fails belongs to the operations that use it, directly or
// through a value built from it. It was reported on whichever operation came first, and the one
// that used it was sent with the text {{$…}}, where a declared 400 then passed.
func TestAFailedEnvironmentValueStopsOnlyTheOperationsThatUseIt(t *testing.T) {
	var mu sync.Mutex
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		if strings.Contains(r.URL.Path, "{") {
			w.WriteHeader(400)
		}
	}))
	defer srv.Close()
	spec, err := openapi.ParseBytes([]byte(badValueSpec), "yaml")
	if err != nil {
		t.Fatal(err)
	}
	env := &domain.Environment{SchemaVersion: "1", Variables: []domain.EnvironmentVariable{
		{Name: "itemId", Value: "{{$noSuchFunction}}"},
		{Name: "orderId", Value: "order-{{itemId}}"},
	}}

	result := conformance.New(executor.New(executor.Options{})).Run(context.Background(), spec, srv.URL, env, conformance.Options{})
	list, err := conformance.ListNeeds(spec, srv.URL, env, conformance.Options{})
	if err != nil {
		t.Fatal(err)
	}
	blocked := map[string]string{}
	for _, op := range result.Operations {
		blocked[op.SpecPath] = op.Blocked
	}
	listed := map[string]string{}
	for _, op := range list.Operations {
		listed[op.SpecPath] = op.Blocked
	}
	for name, got := range map[string]map[string]string{"run": blocked, "list": listed} {
		if got["/a"] != "" {
			t.Errorf("%s: /a does not use the value: %s", name, got["/a"])
		}
		for _, p := range []string{"/items/{itemId}", "/orders/{orderId}"} {
			if !strings.Contains(got[p], "noSuchFunction") || !strings.Contains(got[p], "{{itemId}}") {
				t.Errorf("%s: %s must name the failure and the value: %q", name, p, got[p])
			}
		}
	}
	if len(paths) != 1 || paths[0] != "/a" {
		t.Errorf("only /a may be sent: %v", paths)
	}

	paths = nil
	conformance.NewNegative(executor.New(executor.Options{})).Run(context.Background(), spec, srv.URL, env, conformance.Options{})
	for _, p := range paths {
		if strings.Contains(p, "{") || strings.Contains(p, "noSuch") {
			t.Errorf("a probe was sent with the text: %s", p)
		}
	}
}
