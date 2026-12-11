package conformance_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/conformance"
	"github.com/fuvito/api-workbench/packages/core/openapi"
)

// one operation that got no answer, one that answered but whose probe got none
func partlyAnswered() (*conformance.ConformResult, *conformance.NegativeResult) {
	return &conformance.ConformResult{Operations: []conformance.OperationResult{
			{Method: "GET", Path: "/slow", Error: "timeout"},
			{Method: "GET", Path: "/ok", StatusCode: 200},
		}}, &conformance.NegativeResult{Probes: []conformance.NegativeProbeResult{
			{Method: "GET", Path: "/ok", Kind: openapi.ProbeKind("missing_auth"), Description: "no credentials", Error: "timeout"},
		}}
}

func earlier() []conformance.Violation {
	return []conformance.Violation{
		{Operation: "GET /slow", Check: "CS-RESP-005", Where: "id", Summary: "id is missing"},
		{Operation: "GET /ok", Check: "CS-PROBE-004", Rule: "no credentials", Summary: "no credentials"},
		{Operation: "GET /ok", Check: "CS-RESP-005", Where: "name", Summary: "name is missing"},
	}
}

func writeAndRead(t *testing.T, file string, violations []conformance.Violation) *conformance.Baseline {
	t.Helper()
	if err := conformance.WriteBaselineFile(file, conformance.NewBaseline(violations)); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	b, err := conformance.ParseBaseline(data, file)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// A baseline read from its file does not say which entries are a probe's, so a probe without an
// answer still listed its entry as fixed.
func TestAProbeWithoutAnAnswerFixesNothingInABaselineFile(t *testing.T) {
	result, neg := partlyAnswered()
	base := writeAndRead(t, filepath.Join(t.TempDir(), "b.yaml"), earlier())
	diff := conformance.CompareChecked(conformance.Violations(result, neg), base, conformance.CheckedOperations(result, neg))
	fixed := conformance.WithoutUnchecked(diff.Fixed, neg)
	if len(fixed) != 1 || fixed[0].Where != "name" {
		t.Errorf("only what was checked can be fixed: %v", fixed)
	}
}

func TestRecordingKeepsTheEntriesOfWhatGotNoAnswer(t *testing.T) {
	result, neg := partlyAnswered()
	file := filepath.Join(t.TempDir(), "b.yaml")
	writeAndRead(t, file, earlier())

	b, warning, err := conformance.BaselineToRecord(file, conformance.Violations(result, neg), result, neg)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, v := range b.Violations {
		got[v.Operation+" "+v.Check] = true
	}
	// kept for the operation and the probe that got no answer; the checked one is gone
	for _, want := range []string{"GET /slow CS-RUN-003", "GET /slow CS-RESP-005", "GET /ok CS-PROBE-004"} {
		if !got[want] {
			t.Errorf("%s is not recorded: %v", want, got)
		}
	}
	if got["GET /ok CS-RESP-005"] {
		t.Error("a fixed violation of an answered operation stayed")
	}
	for _, want := range []string{"GET /slow", "GET /ok (probe: no credentials)", "2 earlier entries"} {
		if !strings.Contains(warning, want) {
			t.Errorf("the warning does not say %q: %s", want, warning)
		}
	}

	// without a file there is nothing to keep; a file that cannot be read is not written over
	if _, warning, err := conformance.BaselineToRecord(filepath.Join(t.TempDir(), "new.yaml"), nil, result, neg); err != nil || !strings.Contains(warning, "GET /slow") {
		t.Errorf("%v %s", err, warning)
	}
	bad := filepath.Join(t.TempDir(), "bad.yaml")
	if err := os.WriteFile(bad, []byte("nonsense: ["), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := conformance.BaselineToRecord(bad, nil, result, neg); err == nil {
		t.Error("an unreadable baseline would be replaced and its entries lost")
	}
	answered := &conformance.ConformResult{Operations: []conformance.OperationResult{{Method: "GET", Path: "/ok", StatusCode: 200}}}
	if _, warning, err := conformance.BaselineToRecord(bad, nil, answered, nil); err != nil || warning != "" {
		t.Errorf("all answered: nothing to keep or to warn about: %v %s", err, warning)
	}
}
