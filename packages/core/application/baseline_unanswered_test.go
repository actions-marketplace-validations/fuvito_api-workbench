package application_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/application"
	"github.com/fuvito/api-workbench/packages/core/conformance"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/openapi"
)

// An operation that got no answer was not checked: what a baseline holds for it is neither known
// nor fixed. With the server gone every recorded violation was listed as FIXED.
func TestRunConformance_NoAnswerFixesNothing(t *testing.T) {
	s, err := openapi.ParseBytes([]byte(spec), "yaml")
	if err != nil {
		t.Fatal(err)
	}
	srv := server()
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	run := func(url string, base *conformance.Baseline, negative bool) application.ConformOutput {
		return application.RunConformance(context.Background(), application.ConformInput{Exec: executor.New(executor.Options{}), Spec: s, BaseURL: url, Baseline: base, Negative: negative})
	}
	first := run(srv.URL, nil, true)
	srv.Close()
	if len(first.Violations) == 0 || first.Result.AnsweredNothing() {
		t.Fatalf("a working server: %+v", first.Violations)
	}
	got := run(dead.URL, conformance.NewBaseline(first.Violations), true)
	if !got.Result.AnsweredNothing() {
		t.Error("nothing answered")
	}
	if len(got.Diff.Fixed) != 0 || len(got.Diff.New) == 0 || !got.Failed {
		t.Errorf("fixed %v, new %v, failed %v", got.Diff.Fixed, got.Diff.New, got.Failed)
	}
}
