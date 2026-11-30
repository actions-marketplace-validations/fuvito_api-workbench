package scenario

// Outcome is the verdict of a scenario run. Reports and interfaces read it from here, so that none
// of them can show a pass for a run that sent nothing.
type Outcome string

const (
	OutcomePassed Outcome = "passed"
	OutcomeFailed Outcome = "failed"
	// OutcomeNothingChecked: no step was run (there are none, or each was disabled or skipped), so
	// the run proves nothing. Passed stays true for it, which keeps the exit code 0.
	OutcomeNothingChecked Outcome = "nothing-checked"
)

// Outcome returns the verdict of the run.
func (r *Result) Outcome() Outcome {
	if !r.Passed {
		return OutcomeFailed
	}
	for _, step := range r.Steps {
		if !step.Skipped {
			return OutcomePassed
		}
	}
	return OutcomeNothingChecked
}

// NothingChecked reports whether the run proves nothing.
func (r *Result) NothingChecked() bool { return r.Outcome() == OutcomeNothingChecked }

// NotCompared counts the steps whose response was not compared with the scenario's spec, and how
// many steps the spec applied to. Both are 0 for a run without a spec.
func (r *Result) NotCompared() (notCompared, of int) {
	for _, step := range r.Steps {
		if step.Spec.State == "" {
			continue
		}
		of++
		if step.Spec.State == SpecNotChecked {
			notCompared++
		}
	}
	return notCompared, of
}

// RanWithoutSpec reports whether responses arrived and there was no spec to compare them with. That
// is a normal way to validate a contract, so reports say it as information; a spec that was named
// and cannot be loaded stops the run before this.
func (r *Result) RanWithoutSpec() bool {
	if r.HasSpec {
		return false
	}
	for _, step := range r.Steps {
		if step.Response != nil {
			return true
		}
	}
	return false
}
