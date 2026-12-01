package history

import (
	"sort"
	"time"
)

// Which run says how a scenario stands. A pass never replaces a failure it cannot speak for: one
// from another environment, or one that only part of the scenario ran after.

// The outcome of a logged scenario run.
const (
	RunPassed = "passed"
	RunFailed = "failed"
	// RunStopped is a cancelled run in which nothing failed before it was cancelled.
	RunStopped = "stopped"
	// RunNotRun is a run that sent nothing.
	RunNotRun = "not-run"
)

// What is known about the environment of a logged run.
const (
	EnvUnrecorded = "" // logged before environments were recorded
	EnvNone       = "none"
	EnvFile       = "file"
)

// RunEnvironment is the environment a run actually used. It never holds a value.
type RunEnvironment struct {
	State string
	// Path is relative to the workspace, with slashes, or absolute for a file outside it.
	Path string
	Name string
	// Temporary marks the environment of a temporary demo workspace.
	Temporary bool
}

// Key groups runs: results are kept per environment file, not per server address.
func (e RunEnvironment) Key() string {
	if e.State == EnvFile {
		return EnvFile + ":" + e.Path
	}
	return e.State
}

// Outcome is Status, or what a row without one says.
func (r ScenarioRunRecord) Outcome() string {
	switch {
	case r.Status != "":
		return r.Status
	case r.Passed:
		return RunPassed
	}
	return RunFailed
}

// Full says whether the run started at the first step and was not cancelled.
func (r ScenarioRunRecord) Full() bool { return r.FromStep == 0 && !r.Cancelled }

// Standing is how one scenario stands in one environment.
type Standing struct {
	ScenarioPath string
	Environment  RunEnvironment
	// Current is the run that gives the result, passed or failed. It is nil when only partial or
	// not-run attempts exist, which prove nothing about the whole scenario.
	Current *ScenarioRunRecord
	// Partial and NotRun are attempts after Current that did not replace it.
	Partial *ScenarioRunRecord
	NotRun  *ScenarioRunRecord
	// Latest is the newest attempt of any kind.
	Latest ScenarioRunRecord
}

// Failed reports whether the current result is a failure.
func (s Standing) Failed() bool { return s.Current != nil && s.Current.Outcome() == RunFailed }

func (s *Standing) add(r ScenarioRunRecord) {
	s.Latest, s.Environment = r, r.Environment
	switch outcome := r.Outcome(); {
	case outcome == RunNotRun:
		s.NotRun = &r
	case outcome == RunFailed || (outcome == RunPassed && r.Full()):
		s.Current, s.Partial, s.NotRun = &r, nil, nil
	default: // part of the scenario ran and nothing failed
		s.Partial = &r
	}
}

// Standings returns how every scenario stands in every environment it ran in. runs may be in any
// order; their IDs say which came first.
//
// Runs logged without an environment are kept as their own group until the scenario has a full
// run in a recorded environment. Their environment is unknown, so they are then left to the log.
func Standings(runs []ScenarioRunRecord) []Standing {
	ordered := append([]ScenarioRunRecord(nil), runs...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].ID < ordered[j].ID })

	type key struct{ scenario, env string }
	byKey := map[key]*Standing{}
	replaced := map[string]bool{} // scenarios with a full run in a recorded environment
	var keys []key
	for _, r := range ordered {
		k := key{r.ScenarioPath, r.Environment.Key()}
		s, ok := byKey[k]
		if !ok {
			s = &Standing{ScenarioPath: r.ScenarioPath}
			byKey[k] = s
			keys = append(keys, k)
		}
		s.add(r)
		if r.Environment.State != EnvUnrecorded && r.Full() && r.Outcome() != RunNotRun {
			replaced[r.ScenarioPath] = true
		}
	}
	out := make([]Standing, 0, len(keys))
	for _, k := range keys {
		if k.env == EnvUnrecorded && replaced[k.scenario] {
			continue
		}
		out = append(out, *byKey[k])
	}
	return out
}

// EnvironmentSummary counts the scenarios of one environment.
type EnvironmentSummary struct {
	Environment RunEnvironment
	Scenarios   int
	Passed      int
	Failed      int
	// Incomplete scenarios have only partial or not-run attempts here.
	Incomplete int
	// LastNotRun counts scenarios whose newest attempt sent nothing.
	LastNotRun int
	LatestAt   time.Time
}

// SummarizeEnvironments counts standings per environment, those with failures first and then the
// most recently used.
func SummarizeEnvironments(standings []Standing) []EnvironmentSummary {
	byKey := map[string]*EnvironmentSummary{}
	latestID := map[string]int64{}
	for _, s := range standings {
		k := s.Latest.Environment.Key()
		sum, ok := byKey[k]
		if !ok {
			sum = &EnvironmentSummary{}
			byKey[k] = sum
		}
		if s.Latest.ID > latestID[k] {
			latestID[k], sum.Environment, sum.LatestAt = s.Latest.ID, s.Latest.Environment, s.Latest.ExecutedAt
		}
		sum.Scenarios++
		switch {
		case s.Current == nil:
			sum.Incomplete++
		case s.Failed():
			sum.Failed++
		default:
			sum.Passed++
		}
		if s.Latest.Outcome() == RunNotRun {
			sum.LastNotRun++
		}
	}
	keys := make([]string, 0, len(byKey))
	for k := range byKey {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := byKey[keys[i]], byKey[keys[j]]
		if (a.Failed > 0) != (b.Failed > 0) {
			return a.Failed > 0
		}
		return latestID[keys[i]] > latestID[keys[j]]
	})
	out := make([]EnvironmentSummary, len(keys))
	for i, k := range keys {
		out[i] = *byKey[k]
	}
	return out
}

// A NoteKind says what a person should know after a run.
type NoteKind string

const (
	// NoteFailedElsewhere: this run passed, and the scenario's current result in another
	// environment is a failure.
	NoteFailedElsewhere NoteKind = "failed-elsewhere"
	// NoteStillFailed: this partial run passed and the failure here still counts.
	NoteStillFailed NoteKind = "still-failed"
	// NoteReplacedFailure: this run replaced a failure although the scenario or spec changed.
	NoteReplacedFailure NoteKind = "replaced-changed"
	// NoteUnrecordedFailure: this run removed from the summary a failure whose environment is
	// unknown.
	NoteUnrecordedFailure NoteKind = "unrecorded-failure"
)

// Note is one thing to say about a run in which nothing failed. It states what ran; it does not
// claim that anything is hidden or unfixed.
type Note struct {
	Kind NoteKind
	// Other is the earlier failing run the note is about.
	Other ScenarioRunRecord
	// Changed says the scenario or spec differs between the two runs. It stays false when either
	// run has no mark to compare.
	Changed bool
}

func changed(a, b ScenarioRunRecord) bool {
	differs := func(x, y string) bool { return x != "" && y != "" && x != y }
	// a spec that was added or removed is a change too, once both runs have marks
	specSet := a.ScenarioMark != "" && b.ScenarioMark != "" && (a.SpecMark == "") != (b.SpecMark == "")
	return differs(a.ScenarioMark, b.ScenarioMark) || differs(a.SpecMark, b.SpecMark) || specSet
}

// NotesFor returns what to say about the run with the given ID. runs holds every logged run of
// that scenario, the new one included.
func NotesFor(runs []ScenarioRunRecord, id int64) []Note {
	var this *ScenarioRunRecord
	var before []ScenarioRunRecord
	for i := range runs {
		if runs[i].ID == id {
			this = &runs[i]
		} else if runs[i].ID < id {
			before = append(before, runs[i])
		}
	}
	if this == nil || (this.Outcome() != RunPassed && this.Outcome() != RunStopped) {
		return nil
	}
	var notes []Note
	after := Standings(append(append([]ScenarioRunRecord(nil), before...), *this))
	kept := map[string]bool{}
	for _, s := range after {
		kept[s.Latest.Environment.Key()] = true
	}
	for _, s := range Standings(before) {
		if s.ScenarioPath != this.ScenarioPath || !s.Failed() {
			continue
		}
		other, isChanged := *s.Current, changed(*s.Current, *this)
		switch k := other.Environment.Key(); {
		case !kept[k]:
			notes = append(notes, Note{Kind: NoteUnrecordedFailure, Other: other})
		case k != this.Environment.Key():
			if this.Outcome() == RunPassed {
				notes = append(notes, Note{Kind: NoteFailedElsewhere, Other: other, Changed: isChanged})
			}
		case !this.Full():
			notes = append(notes, Note{Kind: NoteStillFailed, Other: other, Changed: isChanged})
		case isChanged:
			notes = append(notes, Note{Kind: NoteReplacedFailure, Other: other, Changed: true})
		}
	}
	sort.Slice(notes, func(i, j int) bool { return notes[i].Other.ID > notes[j].Other.ID })
	return notes
}
