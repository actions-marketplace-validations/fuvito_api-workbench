package conformance

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

const maxNamedUnanswered = 10

// BaselineToRecord is the baseline to write at path after a run. What got no answer was not
// checked, so recording it must not forget what the file already holds for it: those entries are
// kept, beside the "no response" of this run, and the warning names what did not answer. The
// warning is empty when everything sent was answered. A run in which nothing answered records
// nothing (see AnsweredNothing), which the caller checks first.
func BaselineToRecord(path string, current []Violation, r *ConformResult, neg *NegativeResult) (*Baseline, string, error) {
	operations, probes := map[string]bool{}, map[string]bool{}
	var named []string
	if r != nil {
		for _, op := range r.Operations {
			if !op.Skipped && op.Blocked == "" && op.Error != "" {
				operations[op.Method+" "+op.Path] = true
				named = append(named, SpecStyle(op.Method+" "+op.Path))
			}
		}
	}
	if neg != nil {
		for _, p := range neg.Probes {
			if name := p.Method + " " + p.Path; !p.Skipped && p.Error != "" && !operations[name] {
				probes[name+"\x00"+p.Description] = true
				named = append(named, SpecStyle(name)+" (probe: "+p.Description+")")
			}
		}
	}
	if len(named) == 0 {
		return NewBaseline(current), "", nil
	}

	var previous *Baseline
	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, "", fmt.Errorf("the baseline that is there cannot be read, so what it holds for the operations without an answer would be lost: %w", err)
	default:
		if previous, err = ParseBaseline(data, path); err != nil {
			return nil, "", fmt.Errorf("the baseline that is there cannot be read, so what it holds for the operations without an answer would be lost: %w. Repair it, or delete it and record again", err)
		}
	}

	all := append([]Violation(nil), current...)
	kept, old := 0, ""
	if previous != nil && previous.Legacy {
		old = " The file there is in the old format (schemaVersion 1), whose entries cannot be carried over."
	} else if previous != nil {
		recorded := map[string]bool{}
		for _, v := range current {
			recorded[v.Key()] = true
		}
		for _, v := range previous.Violations {
			if (operations[v.Operation] || probes[v.Operation+"\x00"+v.Rule]) && !recorded[v.Key()] {
				all = append(all, v)
				kept++
			}
		}
	}
	if len(named) > maxNamedUnanswered {
		named = append(named[:maxNamedUnanswered], fmt.Sprintf("and %d more", len(named)-maxNamedUnanswered))
	}
	entries := "entries"
	if kept == 1 {
		entries = "entry"
	}
	warning := fmt.Sprintf("No answer from: %s. A missing answer of an operation is recorded as such, so later runs accept it; %d earlier %s for what did not answer %s kept.%s Record again once everything answers, unless it is meant not to.",
		strings.Join(named, ", "), kept, entries, map[bool]string{true: "was", false: "were"}[kept == 1], old)
	return NewBaseline(all), warning, nil
}
