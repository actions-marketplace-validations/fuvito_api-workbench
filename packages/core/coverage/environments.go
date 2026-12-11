package coverage

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/openapi"
)

// A stored entry keeps each operation's latest result twice over: across all environments, as
// releases before this one read it, and per environment. A pass in one environment must not make a
// failure in another read as fixed, so what is shown for all environments is worked out from both.

const (
	// NoEnvironment is the key of runs made without an environment.
	NoEnvironment = "none"
	// Unrecorded names, when read, the results whose environment was not stored: those written by
	// earlier releases. It is never written.
	Unrecorded = "unrecorded"

	bundlePrefix = "bundle environment "
)

// EnvironmentCoverage is the latest result of each operation run with one environment.
type EnvironmentCoverage struct {
	LastRunAt        time.Time                  `json:"lastRunAt"`
	OperationResults map[string]OperationResult `json:"operationResults"`
}

// EnvironmentView is one environment's results, as they are read.
type EnvironmentView struct {
	Key, Label       string
	LastRunAt        time.Time
	OperationResults map[string]OperationResult
}

// EnvironmentKey is the key results are kept under for an environment file: its path inside the
// workspace, or its full path when it is outside, so the app and clrsig agree. envFile is absolute or
// relative to the current folder; empty means no environment.
func EnvironmentKey(workspacePath, envFile string) string {
	if envFile == "" {
		return NoEnvironment
	}
	return nameOfFile(workspacePath, envFile)
}

// BundleEnvironmentKey is the key for an environment that is written inside a bundle.
func BundleEnvironmentKey(name string) string { return bundlePrefix + name }

// EnvironmentLabel is the key as a person reads it.
func EnvironmentLabel(key string) string {
	switch key {
	case NoEnvironment:
		return "No environment"
	case Unrecorded:
		return "Earlier runs, environment not recorded"
	}
	return key
}

// Run is one run's contribution to the coverage of a spec.
type Run struct {
	// Environment is the key from EnvironmentKey or BundleEnvironmentKey.
	Environment string
	Passed      bool
	Coverage    *openapi.ScenarioCoverageResult
	At          time.Time
}

// Record adds a run to the stored entry.
func (sc *StoredCoverage) Record(run Run) {
	sc.TotalRuns++
	sc.LastRunAt = run.At
	if run.Passed {
		sc.PassedRuns++
	} else {
		sc.FailedRuns++
	}
	exercised := make([]string, 0, len(run.Coverage.Exercised))
	for _, op := range run.Coverage.Exercised {
		exercised = append(exercised, op.String())
	}
	sc.Exercised = MergeExercised(sc.Exercised, exercised)
	sc.TotalOps = run.Coverage.Total
	if sc.OperationResults == nil {
		sc.OperationResults = map[string]OperationResult{}
	}
	key := run.Environment
	if key == "" {
		key = NoEnvironment
	}
	if sc.Environments == nil {
		sc.Environments = map[string]EnvironmentCoverage{}
	}
	env := sc.Environments[key]
	env.LastRunAt = run.At
	if env.OperationResults == nil {
		env.OperationResults = map[string]OperationResult{}
	}
	for _, er := range run.Coverage.ExercisedResults {
		name := er.String()
		sc.OperationResults[name] = merged(sc.OperationResults[name], er, run.At)
		env.OperationResults[name] = merged(env.OperationResults[name], er, run.At)
	}
	sc.Environments[key] = env
}

func merged(prev OperationResult, er openapi.ExercisedResult, at time.Time) OperationResult {
	return OperationResult{
		LastPassed:        er.Passed,
		LastRunAt:         at,
		StatusCodes:       MergeStatusCodes(prev.StatusCodes, er.StatusCodes),
		HadAuth:           prev.HadAuth || er.HadAuth,
		LastDurationMs:    MergeDuration(prev, er.LastDurationMs, er.SlowestDurationMs),
		SlowestDurationMs: max(prev.SlowestDurationMs, er.SlowestDurationMs),
	}
}

// combined is each operation's standing across all environments: failing when its latest result in
// any environment failed. What was seen of it (status codes, credentials, times) stays that of all
// runs together. A failing operation carries the time of its newest failure and where it fails.
func (sc StoredCoverage) combined() map[string]OperationResult {
	if len(sc.Environments) == 0 {
		return sc.OperationResults
	}
	out := maps.Clone(sc.OperationResults)
	if out == nil {
		out = map[string]OperationResult{}
	}
	keys := slices.Sorted(maps.Keys(sc.Environments))
	for name, latest := range out {
		var newest, failedAt time.Time
		var failedIn []string
		for _, key := range keys {
			res, ok := sc.Environments[key].OperationResults[name]
			if !ok {
				continue
			}
			if res.LastRunAt.After(newest) {
				newest = res.LastRunAt
			}
			if !res.LastPassed {
				failedIn = append(failedIn, EnvironmentLabel(key))
				if res.LastRunAt.After(failedAt) {
					failedAt = res.LastRunAt
				}
			}
		}
		// a newer result that no environment holds was written by an earlier release
		unrecorded := latest.LastRunAt.After(newest)
		if unrecorded && !latest.LastPassed {
			failedIn = append(failedIn, EnvironmentLabel(Unrecorded))
			failedAt = latest.LastRunAt
		}
		if len(failedIn) > 0 {
			latest.LastPassed, latest.LastRunAt, latest.FailedIn = false, failedAt, failedIn
			out[name] = latest
		}
	}
	return out
}

// views lists the environments that have results, in order of their keys, followed by the results of
// operations no environment holds. Empty when nothing was stored per environment.
func (sc StoredCoverage) views() []EnvironmentView {
	if len(sc.Environments) == 0 {
		return nil
	}
	var out []EnvironmentView
	held := map[string]time.Time{}
	for _, key := range slices.Sorted(maps.Keys(sc.Environments)) {
		env := sc.Environments[key]
		out = append(out, EnvironmentView{Key: key, Label: EnvironmentLabel(key), LastRunAt: env.LastRunAt, OperationResults: env.OperationResults})
		for name, res := range env.OperationResults {
			if res.LastRunAt.After(held[name]) {
				held[name] = res.LastRunAt
			}
		}
	}
	rest := EnvironmentView{Key: Unrecorded, Label: EnvironmentLabel(Unrecorded), OperationResults: map[string]OperationResult{}}
	for name, res := range sc.OperationResults {
		if at, ok := held[name]; !ok || res.LastRunAt.After(at) {
			rest.OperationResults[name] = res
			if res.LastRunAt.After(rest.LastRunAt) {
				rest.LastRunAt = res.LastRunAt
			}
		}
	}
	if len(rest.OperationResults) > 0 {
		out = append(out, rest)
	}
	return out
}

// In is the report with the results of one environment only. Coverage stays that of all runs: an
// operation covered elsewhere has no result here. An empty key keeps the report of all environments.
func (r Report) In(key string) (Report, error) {
	if key == "" {
		return r, nil
	}
	var known []string
	for _, v := range r.Environments {
		if v.Key == key {
			r.Environment, r.OperationResults, r.LastRunAt = key, v.OperationResults, v.LastRunAt
			return r, nil
		}
		known = append(known, v.Key)
	}
	sort.Strings(known)
	return Report{}, fmt.Errorf("no coverage was recorded for the environment %q (recorded: %s)", filepath.ToSlash(key), strings.Join(known, ", "))
}
