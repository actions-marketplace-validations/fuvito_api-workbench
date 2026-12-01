package history_test

import (
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/history"
)

func TestNoteMessages(t *testing.T) {
	failed := run(1, "after", "fail")
	passed := run(2, "before", "pass")
	passed.ScenarioMark = "edited"
	notes := history.NotesFor([]history.ScenarioRunRecord{failed, passed}, 2)
	if len(notes) != 1 {
		t.Fatalf("%+v", notes)
	}
	got := notes[0].Message(passed)
	for _, want := range []string{`Passed in "before". This scenario's current result in "after" is a failure (run of `, "changed since that run."} {
		if !strings.Contains(got, want) {
			t.Errorf("want %q in %q", want, got)
		}
	}
	// two files with one name are told apart
	other := run(1, "x/ci.yaml", "fail")
	here := run(2, "y/ci.yaml", "pass")
	other.Environment.Name, here.Environment.Name = "ci", "ci"
	if got := history.NotesFor([]history.ScenarioRunRecord{other, here}, 2)[0].Message(here); !strings.Contains(got, "(x/ci.yaml)") {
		t.Errorf("same name: %q", got)
	}
}
