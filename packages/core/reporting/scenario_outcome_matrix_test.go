package reporting_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/reporting"
	"github.com/fuvito/api-workbench/packages/core/scenario"
)

func ranScenario(title string, steps ...scenario.StepResult) *scenario.Result {
	return &scenario.Result{Scenario: &domain.Scenario{Title: title}, Passed: true, Steps: steps, ToolVersion: "v9"}
}

// everyRunReport is every report of scenario runs there is. A new format belongs in this map.
func everyRunReport(t *testing.T, results ...*scenario.Result) map[string]string {
	t.Helper()
	must := func(b []byte, err error) string {
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	var runs []reporting.GitHubRun
	for _, r := range results {
		runs = append(runs, reporting.GitHubRun{Result: r})
	}
	out := map[string]string{
		"text of several":     reporting.TextMulti("t", results, nil, time.Second),
		"json of several":     must(reporting.JSONMulti("t", results, nil, time.Second)),
		"junit of several":    must(reporting.JUnitMulti("t", results)),
		"html of several":     must(reporting.HTMLMulti("t", results, time.Second)),
		"markdown of several": string(reporting.MarkdownMulti("t", results, time.Second)),
		"text of a bundle":    reporting.TextBundle("t", results, time.Second),
		"json of a bundle":    must(reporting.JSONBundle("t", results, time.Second)),
		"github":              reporting.RunGitHub(runs),
	}
	if len(results) == 1 {
		out["text"] = reporting.Text(results[0])
		out["json"] = must(reporting.JSON(results[0]))
		out["junit"] = must(reporting.JUnit(results[0]))
		out["html"] = must(reporting.HTML(results[0], nil))
		out["markdown"] = string(reporting.Markdown(results[0], nil))
	}
	return out
}

func TestEveryRunReportAgreesThatNothingWasChecked(t *testing.T) {
	for cause, result := range map[string]*scenario.Result{
		"no steps":               ranScenario("s"),
		"every step was skipped": ranScenario("s", scenario.StepResult{Label: "a", Skipped: true, SkipReason: "the step is disabled"}),
	} {
		for format, text := range everyRunReport(t, result) {
			switch {
			case strings.HasPrefix(format, "json"):
				var doc struct {
					Passed  bool
					Outcome string
				}
				if err := json.Unmarshal([]byte(text), &doc); err != nil || doc.Passed || doc.Outcome != "nothing-checked" {
					t.Errorf("%s, %s: %v passed=%v outcome=%q", cause, format, err, doc.Passed, doc.Outcome)
				}
			case strings.HasPrefix(format, "junit"):
				if !strings.Contains(text, `name="nothing checked"`) || !strings.Contains(text, "<error ") {
					t.Errorf("%s, %s has no case that says so:\n%s", cause, format, text)
				}
			default:
				if !strings.Contains(text, "NOTHING CHECKED") && !strings.Contains(text, "checked nothing") {
					t.Errorf("%s, %s does not say so:\n%s", cause, format, text)
				}
				if strings.Contains(text, "PASSED") || strings.Contains(text, `class="verdict ok"`) {
					t.Errorf("%s, %s shows a pass:\n%s", cause, format, text)
				}
			}
		}
	}
}

func TestSeveralScenariosSayHowManyCheckedNothing(t *testing.T) {
	passed := ranScenario("ran", scenario.StepResult{Label: "a", Passed: true})
	for format, text := range everyRunReport(t, passed, ranScenario("empty")) {
		switch {
		case strings.HasPrefix(format, "json"):
			if !strings.Contains(text, `"nothingChecked": 1`) {
				t.Errorf("%s:\n%s", format, text)
			}
		case strings.HasPrefix(format, "junit"):
			if !strings.Contains(text, `name="nothing checked"`) {
				t.Errorf("%s:\n%s", format, text)
			}
		default:
			if !strings.Contains(text, "checked nothing") && !strings.Contains(text, "NOTHING CHECKED") {
				t.Errorf("%s:\n%s", format, text)
			}
			if strings.Contains(text, "2/2 scenarios passed") || strings.Contains(text, "2 passed, 0 failed.") {
				t.Errorf("%s counts it as passed:\n%s", format, text)
			}
		}
	}
}

// A response that was not compared with the spec is said so in every format, not only in text.
func TestEveryRunReportSaysWhatWasNotCompared(t *testing.T) {
	result := ranScenario("s",
		scenario.StepResult{Label: "a", Passed: true, Spec: scenario.SpecCheck{State: scenario.SpecMatched}},
		scenario.StepResult{Label: "b", Passed: true, Spec: scenario.SpecCheck{State: scenario.SpecNotChecked, Reason: "no matching operation in the spec"}})
	for format, text := range everyRunReport(t, result) {
		want := []string{"no matching operation in the spec"}
		switch {
		case strings.HasPrefix(format, "json"):
			want = append(want, `"notCompared": 1`, `"state": "not-checked"`)
		case format == "github":
			want = []string{"1 responses were not compared with the spec"}
		}
		for _, w := range want {
			if !strings.Contains(text, w) {
				t.Errorf("%s lacks %q:\n%s", format, w, text)
			}
		}
	}
	all := ranScenario("s", scenario.StepResult{Label: "a", Passed: true, Spec: scenario.SpecCheck{State: scenario.SpecMatched}})
	for format, text := range everyRunReport(t, all) {
		if strings.Contains(text, "were not compared") || strings.Contains(text, "not compared with the spec:") {
			t.Errorf("%s speaks of an unchecked response although there is none:\n%s", format, text)
		}
	}
}

// Scripts read these names. Removing or renaming one needs a new RunReportVersion.
func TestRunJSONFieldNames(t *testing.T) {
	reports := everyRunReport(t, ranScenario("s", scenario.StepResult{Label: "a", Passed: true}))
	for format, want := range map[string]string{
		"json":             "clrsigVersion counts durationMs outcome passed reportVersion scenario specUsed steps",
		"json of several":  "clrsigVersion counts durationMs outcome passed reportVersion run scenarios",
		"json of a bundle": "bundle clrsigVersion counts durationMs outcome passed reportVersion scenarios",
	} {
		var doc map[string]any
		if err := json.Unmarshal([]byte(reports[format]), &doc); err != nil {
			t.Fatal(err)
		}
		var got []string
		for k := range doc {
			got = append(got, k)
		}
		slices.Sort(got)
		if strings.Join(got, " ") != want {
			t.Errorf("%s fields: %v, want %s", format, got, want)
		}
		if doc["reportVersion"] != reporting.RunReportVersion || doc["clrsigVersion"] != "v9" {
			t.Errorf("%s header: %v %v", format, doc["reportVersion"], doc["clrsigVersion"])
		}
	}
}
