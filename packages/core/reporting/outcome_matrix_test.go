package reporting_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/application"
	"github.com/fuvito/api-workbench/packages/core/conformance"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/reporting"
)

const outcomeReadSpec = `openapi: 3.0.3
info: {title: t, version: "1"}
paths:
  /a:
    get:
      tags: [x]
      responses: {"200": {description: ok}}
`

const outcomeWriteSpec = `openapi: 3.0.3
info: {title: t, version: "1"}
paths:
  /a:
    post:
      responses: {"200": {description: ok}}
`

const outcomeNeedsValueSpec = `openapi: 3.0.3
info: {title: t, version: "1"}
paths:
  /a/{id}:
    get:
      parameters: [{name: id, in: path, required: true, schema: {type: string}}]
      responses: {"200": {description: ok}}
`

const outcomeEmptySpec = `openapi: 3.0.3
info: {title: t, version: "1"}
paths: {}
`

func outcomeRun(t *testing.T, specText string, in application.ConformInput) application.ConformOutput {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	t.Cleanup(srv.Close)
	spec, err := openapi.ParseBytes([]byte(specText), "yaml")
	if err != nil {
		t.Fatal(err)
	}
	in.Exec, in.Spec, in.BaseURL = executor.New(executor.Options{}), spec, srv.URL
	return application.RunConformance(context.Background(), in)
}

// renderAll is every conformance report there is. A new format belongs in this map.
func renderAll(t *testing.T, out application.ConformOutput) map[string]string {
	t.Helper()
	must := func(b []byte, err error) string {
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	return map[string]string{
		"text":     reporting.ConformText(out.Result, nil),
		"json":     must(reporting.ConformJSON(out.Result, nil, out.Negative)),
		"junit":    must(reporting.ConformJUnit(out.Result, out.Negative)),
		"html":     must(reporting.ConformHTML(out.Result, nil, out.Negative)),
		"markdown": string(reporting.ConformMarkdown(out.Result, nil, out.Negative)),
		"github":   reporting.ConformGitHub(out.Result, out.Negative, nil),
	}
}

// No format may show a pass for a run that judged nothing, whatever the reason.
func TestEveryReportAgreesThatNothingWasChecked(t *testing.T) {
	causes := map[string]application.ConformOutput{
		"a path filter that matches nothing": outcomeRun(t, outcomeReadSpec, application.ConformInput{Paths: []string{"/nomatch"}}),
		"a tag filter that matches nothing":  outcomeRun(t, outcomeReadSpec, application.ConformInput{Tags: []string{"nomatch"}}),
		"read-only on a spec of writes":      outcomeRun(t, outcomeWriteSpec, application.ConformInput{ReadOnly: true}),
		"the same with negative probes":      outcomeRun(t, outcomeWriteSpec, application.ConformInput{ReadOnly: true, Negative: true}),
		"a spec with no operations":          outcomeRun(t, outcomeEmptySpec, application.ConformInput{}),
	}
	for cause, out := range causes {
		if got := out.Result.Outcome(out.Negative); got != conformance.OutcomeNothingChecked {
			t.Errorf("%s: outcome %q", cause, got)
		}
		reports := renderAll(t, out)
		var doc struct {
			Passed  bool   `json:"passed"`
			Outcome string `json:"outcome"`
		}
		if err := json.Unmarshal([]byte(reports["json"]), &doc); err != nil {
			t.Fatal(err)
		}
		if doc.Passed || doc.Outcome != "nothing-checked" {
			t.Errorf("%s, json: passed=%v outcome=%q", cause, doc.Passed, doc.Outcome)
		}
		for _, format := range []string{"text", "html", "markdown", "github"} {
			if !strings.Contains(reports[format], "NOTHING CHECKED") {
				t.Errorf("%s, %s does not say nothing was checked:\n%s", cause, format, reports[format])
			}
		}
		for _, format := range []string{"text", "html", "markdown"} {
			if strings.Contains(reports[format], "PASSED") || strings.Contains(reports[format], `class="verdict ok"`) {
				t.Errorf("%s, %s still shows a pass:\n%s", cause, format, reports[format])
			}
		}
		if !strings.Contains(reports["junit"], `name="nothing checked"`) || !strings.Contains(reports["junit"], "<error ") {
			t.Errorf("%s, junit has no failing case that says so:\n%s", cause, reports["junit"])
		}
	}
}

func TestAChangeThatTouchesNoOperationIsNeitherPassNorError(t *testing.T) {
	out := outcomeRun(t, outcomeReadSpec, application.ConformInput{
		OnlyOperations: map[string]bool{},
		Scope:          &conformance.Scope{ChangedAgainst: "main", Unchanged: 1},
	})
	reports := renderAll(t, out)
	if !strings.Contains(reports["json"], `"outcome": "nothing-changed"`) {
		t.Errorf("json:\n%s", reports["json"])
	}
	for _, format := range []string{"html", "markdown"} {
		if !strings.Contains(reports[format], "NOTHING CHECKED: no operation changed") || strings.Contains(reports[format], "PASSED") {
			t.Errorf("%s:\n%s", format, reports[format])
		}
	}
	if strings.Contains(reports["junit"], "<error") || strings.Contains(reports["junit"], "<failure") {
		t.Errorf("junit must not fail a pull request that changed no operation:\n%s", reports["junit"])
	}
	if strings.Contains(reports["github"], "::error") || strings.Contains(reports["github"], "::warning") {
		t.Errorf("github:\n%s", reports["github"])
	}
}

func TestOperationsThatWereNotSentNeverPass(t *testing.T) {
	out := outcomeRun(t, outcomeNeedsValueSpec, application.ConformInput{})
	if got := out.Result.Outcome(out.Negative); got != conformance.OutcomeFailed {
		t.Fatalf("outcome %q", got)
	}
	for format, text := range renderAll(t, out) {
		if strings.Contains(text, "PASSED") || strings.Contains(text, `"passed": true`) {
			t.Errorf("%s shows a pass:\n%s", format, text)
		}
	}
}

func TestEveryReportStatesTheFilters(t *testing.T) {
	out := outcomeRun(t, outcomeReadSpec, application.ConformInput{Tags: []string{"x"}, Paths: []string{"/a"}, ReadOnly: true, ToolVersion: "v9.9.9"})
	reports := renderAll(t, out)
	for _, format := range []string{"text", "html", "markdown", "github", "junit"} {
		for _, want := range []string{"--tags x", "--paths /a", "--read-only"} {
			if !strings.Contains(reports[format], want) {
				t.Errorf("%s does not state %s:\n%s", format, want, reports[format])
			}
		}
	}
	for _, want := range []string{`"clrsigVersion": "v9.9.9"`, `"outcome": "passed"`, `"readOnly": true`, `"total": 1`} {
		if !strings.Contains(reports["json"], want) {
			t.Errorf("json lacks %s:\n%s", want, reports["json"])
		}
	}
	plain := renderAll(t, outcomeRun(t, outcomeReadSpec, application.ConformInput{}))
	for format, text := range plain {
		if strings.Contains(text, "Limited by") || strings.Contains(text, `"filters"`) {
			t.Errorf("%s mentions filters on an unfiltered run:\n%s", format, text)
		}
	}
}

// Scripts read these names. Removing or renaming one needs a new ConformReportVersion.
func TestConformJSONFieldNames(t *testing.T) {
	out := outcomeRun(t, outcomeReadSpec, application.ConformInput{Paths: []string{"/a"}, ToolVersion: "v1"})
	var doc map[string]any
	if err := json.Unmarshal([]byte(renderAll(t, out)["json"]), &doc); err != nil {
		t.Fatal(err)
	}
	keys := func(m map[string]any) []string {
		var k []string
		for name := range m {
			k = append(k, name)
		}
		slices.Sort(k)
		return k
	}
	for what, c := range map[string]struct {
		got  []string
		want string
	}{
		"top level": {keys(doc), "baseURL clrsigVersion counts durationMs filters operations outcome passed reportVersion specTitle specVersion"},
		"counts":    {keys(doc["counts"].(map[string]any)), "failed notSent passed skipped total"},
		"filters":   {keys(doc["filters"].(map[string]any)), "paths"},
	} {
		if strings.Join(c.got, " ") != c.want {
			t.Errorf("%s fields: %v, want %s", what, c.got, c.want)
		}
	}
	if doc["reportVersion"] != reporting.ConformReportVersion {
		t.Errorf("reportVersion %v", doc["reportVersion"])
	}
}
