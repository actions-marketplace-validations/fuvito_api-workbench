package conformance

import "strings"

// Outcome is the verdict of a conformance run. Every report and interface reads it from here, so
// that none of them can show a pass the others do not.
type Outcome string

const (
	OutcomePassed Outcome = "passed"
	OutcomeFailed Outcome = "failed"
	// OutcomeNothingChecked: no operation and no probe was judged, so the run proves nothing.
	OutcomeNothingChecked Outcome = "nothing-checked"
	// OutcomeNothingChanged: the run was limited to what a change touched, and the change touched no
	// operation. There was rightly nothing to check, which is still not a pass.
	OutcomeNothingChanged Outcome = "nothing-changed"
)

// NothingJudged reports whether the outcome stands for a run that judged nothing.
func (o Outcome) NothingJudged() bool {
	return o == OutcomeNothingChecked || o == OutcomeNothingChanged
}

// Outcome is the verdict of the run and, when neg is not nil, of its negative probes. With a
// baseline it follows the baseline, as the exit code does.
func (r *ConformResult) Outcome(neg *NegativeResult) Outcome {
	passed, failed, _ := r.Counts()
	judged := passed + failed
	probeFailed := false
	if neg != nil {
		probePassed, probesFailed, _, probesErrored := neg.Counts()
		judged += probePassed + probesFailed + probesErrored
		probeFailed = neg.FailingProbes() > 0 || probesErrored > 0
	}
	switch {
	case judged == 0 && r.Scope != nil && len(r.Scope.Checked) == 0:
		return OutcomeNothingChanged
	case judged == 0:
		return OutcomeNothingChecked
	case r.BaselineApplied:
		if r.BaselineClean {
			return OutcomePassed
		}
		return OutcomeFailed
	case failed > 0 || probeFailed:
		return OutcomeFailed
	}
	return OutcomePassed
}

// Filters are what limited a run to part of the spec.
type Filters struct {
	Tags     []string `json:"tags,omitempty"`
	Paths    []string `json:"paths,omitempty"`
	ReadOnly bool     `json:"readOnly,omitempty"`
}

// Line names the filters in the words of the command line; it is empty for a run without any.
func (f Filters) Line() string {
	var parts []string
	if len(f.Tags) > 0 {
		parts = append(parts, "--tags "+strings.Join(f.Tags, ","))
	}
	if len(f.Paths) > 0 {
		parts = append(parts, "--paths "+strings.Join(f.Paths, ","))
	}
	if f.ReadOnly {
		parts = append(parts, "--read-only")
	}
	if len(parts) == 0 {
		return ""
	}
	return "Limited by " + strings.Join(parts, "  ")
}

// IsZero reports whether the run had no filter.
func (f Filters) IsZero() bool { return len(f.Tags) == 0 && len(f.Paths) == 0 && !f.ReadOnly }
