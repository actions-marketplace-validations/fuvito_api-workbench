package reporting_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/reporting"
	"github.com/fuvito/api-workbench/packages/core/scenario"
)

// The request command, the run report and (through executor.Explain) the app say the same thing.
func TestRequestAndRunReportsExplainANetworkError(t *testing.T) {
	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closed.Close()
	req := &domain.Request{Method: domain.MethodGET, URL: closed.URL}
	_, err := executor.New(executor.Options{}).Execute(context.Background(), req)
	want := executor.Explain(err)
	if want == nil {
		t.Fatalf("no explanation for %v", err)
	}

	text := reporting.TextRequest("GET", closed.URL, nil, nil, err)
	for _, part := range append([]string{"ERROR: ", want.What, "What to check:"}, want.Check...) {
		if !strings.Contains(text, part) {
			t.Errorf("request text lacks %q:\n%s", part, text)
		}
	}
	raw, _ := reporting.JSONRequest("GET", closed.URL, nil, nil, err)
	var doc struct {
		Error       string
		Explanation *executor.Explanation
	}
	if json.Unmarshal(raw, &doc) != nil || doc.Explanation == nil || doc.Explanation.What != want.What || doc.Error != err.Error() {
		t.Errorf("request JSON: %s", raw)
	}

	result := scenario.New(executor.New(executor.Options{})).Run(context.Background(),
		&domain.Scenario{Title: "s", Steps: []domain.ScenarioStep{{Label: "a", Request: req}}}, nil)
	run := reporting.Text(result)
	if !strings.Contains(run, "error: ") || !strings.Contains(run, want.What) || !strings.Contains(run, want.Check[0]) {
		t.Errorf("run text:\n%s", run)
	}
}
