package history

import "strings"

// Where says in which environment a run took place, for use inside a sentence.
func (e RunEnvironment) Where() string {
	switch e.State {
	case EnvFile:
		return `in "` + e.Name + `"`
	case EnvNone:
		return "with no environment"
	}
	return "in an environment that was not recorded"
}

// Message is the note as a sentence about the run this. It says what ran and claims no more.
func (n Note) Message(this ScenarioRunRecord) string {
	where := n.Other.Environment.Where()
	// two files can carry one name, which the sentence must not confuse
	if o, t := n.Other.Environment, this.Environment; o.State == EnvFile && t.State == EnvFile && o.Name == t.Name && o.Path != t.Path {
		where += " (" + o.Path + ")"
	}
	when := " (run of " + n.Other.ExecutedAt.Local().Format("Jan 2, 15:04") + ")"
	var text []string
	switch n.Kind {
	case NoteFailedElsewhere:
		passed := "Passed " + this.Environment.Where() + "."
		if !this.Full() {
			passed = "The steps run " + this.Environment.Where() + " passed."
		}
		text = append(text, passed, "This scenario's current result "+where+" is a failure"+when+".")
	case NoteStillFailed:
		text = append(text, "Only part of the scenario ran, so the failure "+where+" from an earlier run still counts"+when+".")
	case NoteReplacedFailure:
		text = append(text, "This run replaced a failure "+where+when+".")
	case NoteUnrecordedFailure:
		text = append(text, "An earlier failure with no recorded environment"+when+" no longer counts on the Workspace page. It stays in the Run Log.")
	}
	if n.Changed {
		text = append(text, "The scenario or its spec changed since that run.")
	}
	return strings.Join(text, " ")
}
