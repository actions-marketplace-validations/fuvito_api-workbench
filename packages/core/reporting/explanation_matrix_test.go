package reporting_test

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fuvito/api-workbench/packages/core/conformance"
	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/scenario"
)

// realNetworkErrors makes the four failures that have an explanation, as Go reports them here.
func realNetworkErrors(t *testing.T) map[string]*domain.Request {
	t.Helper()
	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closed.Close()
	untrusted := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(untrusted.Close)
	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	t.Cleanup(slow.Close)
	t.Cleanup(func() { close(release) })
	get := func(url string, timeout time.Duration) *domain.Request {
		return &domain.Request{Method: domain.MethodGET, URL: url, Timeout: timeout}
	}
	return map[string]*domain.Request{
		"CS-NET-001": get("http://no-such-host.invalid/", 0),
		"CS-NET-002": get(closed.URL, 0),
		"CS-NET-003": get(untrusted.URL, 0),
		"CS-NET-004": get(slow.URL, 200*time.Millisecond),
	}
}

// Every report of a run gives the same explanation, with its catalog ID. GitHub annotations stay
// short and are left out on purpose.
func TestEveryRunReportExplainsANetworkError(t *testing.T) {
	catalog, err := os.ReadFile(filepath.Join("..", "..", "..", "apps", "desktop", "wails", "help", "what-we-check.md"))
	if err != nil {
		t.Fatal(err)
	}
	for id, req := range realNetworkErrors(t) {
		result := scenario.New(executor.New(executor.Options{})).Run(context.Background(),
			&domain.Scenario{Title: "s", Steps: []domain.ScenarioStep{{Label: "a", Request: req}}}, nil)
		e := result.Steps[0].Explanation
		if e == nil || e.ID != id {
			t.Errorf("%s: explanation %+v for %q", id, e, result.Steps[0].Error)
			continue
		}
		if !strings.Contains(string(catalog), "\n| "+id+" |") {
			t.Errorf("%s has no row in the catalog", id)
		}
		for format, text := range everyRunReport(t, result) {
			switch {
			case format == "github":
				continue
			case strings.HasPrefix(format, "json"):
				if !json.Valid([]byte(text)) || !strings.Contains(text, `"id": "`+id+`"`) {
					t.Errorf("%s, %s:\n%s", id, format, text)
				}
				continue
			case strings.HasPrefix(format, "junit"):
				var doc struct {
					Errors []string `xml:"testsuite>testcase>error"`
				}
				if err := xml.Unmarshal([]byte(text), &doc); err != nil || len(doc.Errors) != 1 {
					t.Errorf("%s, %s: %v %v", id, format, err, doc.Errors)
					continue
				}
				text = doc.Errors[0]
			case strings.HasPrefix(format, "html"):
				text = html.UnescapeString(text)
			case strings.HasPrefix(format, "markdown"):
				text = strings.ReplaceAll(text, "\\", "")
			}
			if !strings.Contains(text, e.What) || !strings.Contains(text, id) {
				t.Errorf("%s, %s does not explain:\n%s", id, format, text)
			}
		}

		// conform words its advice itself, but must not see another cause than the explanation does
		_, sendErr := executor.New(executor.Options{}).Execute(context.Background(), req)
		want := map[string]string{"CS-NET-001": conformance.NetUnreachable, "CS-NET-002": conformance.NetUnreachable,
			"CS-NET-003": conformance.NetTLS, "CS-NET-004": conformance.NetTimeout}[id]
		if got := conformance.NetworkErrorKind(sendErr.Error()); got != want {
			t.Errorf("%s: conform reads %q as %q, want %q", id, sendErr, got, want)
		}
	}
}
