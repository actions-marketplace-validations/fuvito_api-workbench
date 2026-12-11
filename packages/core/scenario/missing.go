package scenario

import (
	"fmt"
	"slices"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/redact"
)

// explainMissing says, for a step that was not sent because values were missing, which earlier step
// was to extract them and what became of it. It returns nil when no earlier step declares any of
// them: the step's error already says where a value can be given.
//
// steps are the scenario's steps before this one, and results what happened to each of them.
func explainMissing(missing []string, steps []domain.ScenarioStep, results []StepResult) *executor.Explanation {
	var facts, check []string
	for _, name := range missing {
		// the last step that declares it is the one whose value this step would have used
		for i := len(results) - 1; i >= 0; i-- {
			if !slices.ContainsFunc(steps[i].Extractions, func(e domain.Extraction) bool { return e.Name == name }) {
				continue
			}
			from := fmt.Sprintf("step %d (%s)", i+1, results[i].Label)
			var became string
			switch r := results[i]; {
			case r.Skipped:
				became = "was skipped: " + r.SkipReason
				check = append(check, "See why "+from+" was skipped, and run the scenario so that it runs.")
			case r.Response == nil:
				became = "got no response"
				check = append(check, "Fix the error of "+from+" first.")
			default:
				became = fmt.Sprintf("got a %d response, but the extraction did not find the value", r.Response.StatusCode)
				check = append(check, "Compare the response of "+from+" with the extraction’s path or header name.")
			}
			facts = append(facts, fmt.Sprintf("{{%s}} was to be extracted by %s, which %s.", name, from, strings.TrimSuffix(became, ".")))
			break
		}
	}
	if len(facts) == 0 {
		return nil
	}
	slices.Sort(check)
	return &executor.Explanation{ID: executor.IDMissingValue, Kind: executor.ExplainMissingValue,
		What: strings.Join(facts, " "), Check: slices.Compact(check)}
}

// worthExplaining reports whether a response explanation belongs on a step: only on one that failed,
// and not about a status the step asked for.
func worthExplaining(sr *StepResult) bool {
	if sr.Passed || sr.Skipped || sr.Response == nil {
		return false
	}
	return !slices.ContainsFunc(sr.Assertions, func(a domain.AssertionResult) bool {
		return a.Passed && a.Assertion.Type == domain.AssertionStatus && a.Assertion.Operator == domain.OperatorEq
	})
}

// hideSecrets removes the run's secret values from an explanation, which may repeat what a server
// sent.
func hideSecrets(e *executor.Explanation, secrets, names []string) {
	if e == nil {
		return
	}
	var long []string
	for _, secret := range secrets {
		// shorter than this, replacing would eat ordinary words
		if len(secret) >= 4 {
			long = append(long, secret)
		}
	}
	e.What = redact.HideValues(e.What, long, names, "[redacted]")
}
