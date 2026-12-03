package main

import (
	"time"

	"github.com/fuvito/api-workbench/packages/core/coverage"
	"github.com/fuvito/api-workbench/packages/core/openapi"
)

// OperationResultIO is the Wails IPC representation of a per-operation last-run result.
type OperationResultIO struct {
	LastPassed bool   `json:"lastPassed"`
	LastRunAt  string `json:"lastRunAt,omitempty"`
	// FailedIn names the environments the operation is failing in, in the view of all environments.
	FailedIn []string `json:"failedIn,omitempty"`
	// LastDurationMs and SlowestDurationMs are response times in milliseconds (absent when none was recorded).
	LastDurationMs    int64 `json:"lastDurationMs,omitempty"`
	SlowestDurationMs int64 `json:"slowestDurationMs,omitempty"`
}

// QualityGapIO is the Wails IPC representation of untested error responses for one operation.
type QualityGapIO struct {
	Operation string `json:"operation"`
	Missing   []int  `json:"missing"`
}

// QualityIO is the Wails IPC representation of a coverage quality report.
type QualityIO struct {
	NeverExercised       []string       `json:"neverExercised"`
	HappyPathOnly        []string       `json:"happyPathOnly"`
	SecuredNeverAuthed   []string       `json:"securedNeverAuthed"`
	ErrorsNeverTriggered []QualityGapIO `json:"errorsNeverTriggered"`
}

// AccumulatedCoverageIO is the Wails IPC representation of accumulated spec coverage.
type AccumulatedCoverageIO struct {
	SpecFile         string                       `json:"specFile"`
	Covered          int                          `json:"covered"`
	Total            int                          `json:"total"`
	Percent          float64                      `json:"percent"`
	TotalRuns        int                          `json:"totalRuns"`
	PassedRuns       int                          `json:"passedRuns"`
	FailedRuns       int                          `json:"failedRuns"`
	LastRunAt        string                       `json:"lastRunAt,omitempty"`
	Exercised        []string                     `json:"exercised"`
	Missed           []string                     `json:"missed"`
	OperationResults map[string]OperationResultIO `json:"operationResults,omitempty"`
	Quality          *QualityIO                   `json:"quality,omitempty"`
	// Environments hold each environment's own results. operationResults are those of all of them
	// together: failing when the latest result in any environment failed.
	Environments []CoverageEnvironmentIO `json:"environments"`
}

// CoverageEnvironmentIO is one environment's results of a spec.
type CoverageEnvironmentIO struct {
	Key              string                       `json:"key"`
	Label            string                       `json:"label"`
	LastRunAt        string                       `json:"lastRunAt,omitempty"`
	OperationResults map[string]OperationResultIO `json:"operationResults"`
}

// coverageDirPath / loadStoredCoverage / saveStoredCoverage are thin aliases kept here so the scenario service call sites
// remain unchanged while the real logic lives in packages/core/coverage.

func coverageDirPath(workspacePath string) string { return coverage.DirPath(workspacePath) }
func loadStoredCoverage(wsPath, specFile string, bases ...string) coverage.StoredCoverage {
	return coverage.Load(wsPath, specFile, bases...)
}
func saveStoredCoverage(wsPath string, cov coverage.StoredCoverage) error {
	return coverage.Save(wsPath, cov)
}

// computeCoverage combines the stored coverage with the spec's operations into the report and
// quality signals that both the Contracts page and the exported reports show.
func computeCoverage(stored coverage.StoredCoverage, spec *openapi.Spec) (coverage.Report, *coverage.QualityReport) {
	all := spec.AllOperations()
	allOps := make([]string, len(all))
	for i, op := range all {
		allOps[i] = op.String()
	}
	r := coverage.BuildReport(stored, allOps)
	meta := openapi.ExtractSpecMeta(spec)
	return r, coverage.ComputeQuality(r, meta.DeclaredStatusCodes, meta.SecuredOps)
}

// buildAccumulatedCoverageIO converts a coverage.StoredCoverage + loaded spec into
// the Wails IPC type, computing missed operations from the spec.
func buildAccumulatedCoverageIO(stored coverage.StoredCoverage, spec *openapi.Spec) AccumulatedCoverageIO {
	r, q := computeCoverage(stored, spec)

	lastRun := ""
	if !r.LastRunAt.IsZero() {
		lastRun = r.LastRunAt.Format(time.RFC3339)
	}
	missed := r.Missed
	if missed == nil {
		missed = []string{}
	}
	return AccumulatedCoverageIO{
		SpecFile:         r.SpecFile,
		Covered:          r.Covered,
		Total:            r.Total,
		Percent:          r.Percent,
		TotalRuns:        r.TotalRuns,
		PassedRuns:       r.PassedRuns,
		FailedRuns:       r.FailedRuns,
		LastRunAt:        lastRun,
		Exercised:        r.Exercised,
		Missed:           missed,
		OperationResults: operationResultsIO(r.OperationResults),
		Environments:     environmentsIO(r.Environments),
		Quality:          buildQualityIO(q),
	}
}

func buildQualityIO(q *coverage.QualityReport) *QualityIO {
	if q == nil {
		return nil
	}
	io := &QualityIO{
		NeverExercised:       orEmpty(q.NeverExercised),
		HappyPathOnly:        orEmpty(q.HappyPathOnly),
		SecuredNeverAuthed:   orEmpty(q.SecuredNeverAuthed),
		ErrorsNeverTriggered: []QualityGapIO{},
	}
	for _, gap := range q.ErrorsNeverTriggered {
		missing := gap.Missing
		if missing == nil {
			missing = []int{}
		}
		io.ErrorsNeverTriggered = append(io.ErrorsNeverTriggered, QualityGapIO{
			Operation: gap.Operation,
			Missing:   missing,
		})
	}
	return io
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// reportToIO converts a coverage.Report (from ListAll, which has no Missed) to the IPC type.
func reportToIO(r coverage.Report) AccumulatedCoverageIO {
	lastRun := ""
	if !r.LastRunAt.IsZero() {
		lastRun = r.LastRunAt.Format(time.RFC3339)
	}
	exercised := r.Exercised
	if exercised == nil {
		exercised = []string{}
	}
	missed := r.Missed
	if missed == nil {
		missed = []string{}
	}
	return AccumulatedCoverageIO{
		SpecFile:         r.SpecFile,
		Covered:          r.Covered,
		Total:            r.Total,
		Percent:          r.Percent,
		TotalRuns:        r.TotalRuns,
		PassedRuns:       r.PassedRuns,
		FailedRuns:       r.FailedRuns,
		LastRunAt:        lastRun,
		Exercised:        exercised,
		Missed:           missed,
		OperationResults: operationResultsIO(r.OperationResults),
		Environments:     environmentsIO(r.Environments),
	}
}

func operationResultsIO(results map[string]coverage.OperationResult) map[string]OperationResultIO {
	if len(results) == 0 {
		return nil
	}
	out := make(map[string]OperationResultIO, len(results))
	for k, v := range results {
		item := OperationResultIO{LastPassed: v.LastPassed, FailedIn: v.FailedIn, LastDurationMs: v.LastDurationMs, SlowestDurationMs: v.SlowestDurationMs}
		if !v.LastRunAt.IsZero() {
			item.LastRunAt = v.LastRunAt.Format(time.RFC3339)
		}
		out[k] = item
	}
	return out
}

func environmentsIO(views []coverage.EnvironmentView) []CoverageEnvironmentIO {
	out := []CoverageEnvironmentIO{}
	for _, v := range views {
		item := CoverageEnvironmentIO{Key: v.Key, Label: v.Label, OperationResults: operationResultsIO(v.OperationResults)}
		if item.OperationResults == nil {
			item.OperationResults = map[string]OperationResultIO{}
		}
		if !v.LastRunAt.IsZero() {
			item.LastRunAt = v.LastRunAt.Format(time.RFC3339)
		}
		out = append(out, item)
	}
	return out
}

// accumulateCoverage records one run in the workspace store for specFile and returns the new
// accumulated view. Scenario runs and conformance runs share it, so the Contracts page counts both
// the same way. envFile is the environment file the run used, or empty. bases are the folders a
// relative specFile was written against.
func accumulateCoverage(wsPath, specFile, envFile string, spec *openapi.Spec, cr *openapi.ScenarioCoverageResult, runPassed bool, bases ...string) (AccumulatedCoverageIO, bool) {
	stored := loadStoredCoverage(wsPath, specFile, bases...)
	stored.Record(coverage.Run{Environment: coverage.EnvironmentKey(wsPath, envFile), Passed: runPassed, Coverage: cr, At: time.Now()})
	if err := saveStoredCoverage(wsPath, stored); err != nil {
		return AccumulatedCoverageIO{}, false
	}
	return buildAccumulatedCoverageIO(stored, spec), true
}
