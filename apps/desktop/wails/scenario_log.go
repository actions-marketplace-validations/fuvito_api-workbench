package main

import (
	"context"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/history"
	"github.com/fuvito/api-workbench/packages/core/redact"
	"github.com/fuvito/api-workbench/packages/core/scenario"
)

// The scenario run log: what each run ran against, and what is read back from it.

// Why a run that sent nothing is logged so. These are fixed sentences: an error text can quote a
// file, and with it a password.
const (
	notRunUnreadableScenario = "the scenario file could not be read or parsed"
	notRunUnusableSpec       = "the spec could not be used"
	notRunUnusableEnv        = "the chosen environment could not be used"
	notRunSetupFailed        = "the scenario setup failed"
	notRunAllSkipped         = "every step was skipped or disabled"
)

const maxLoggedTargets = 20

// RunEnvironmentIO names the environment of a logged run. It never carries a value.
type RunEnvironmentIO struct {
	// State is file, none, or empty for a run logged before environments were recorded.
	State     string `json:"state"`
	Path      string `json:"path,omitempty"`
	Name      string `json:"name,omitempty"`
	Temporary bool   `json:"temporary,omitempty"`
}

func runEnvironmentIO(e history.RunEnvironment) RunEnvironmentIO {
	return RunEnvironmentIO{State: e.State, Path: e.Path, Name: e.Name, Temporary: e.Temporary}
}

// runEnvironment describes the environment a run uses: the chosen file at envPath, or the active
// one when envPath is empty. env is nil when there is none, or the chosen file could not be loaded.
func (s *ScenarioService) runEnvironment(envPath string, env *domain.Environment) history.RunEnvironment {
	if envPath == "" {
		if env == nil {
			return history.RunEnvironment{State: history.EnvNone}
		}
		envPath = s.workspace.activeEnvPath
	}
	root := s.workspace.workspacePath
	out := history.RunEnvironment{State: history.EnvFile, Path: filepath.ToSlash(envPath), Temporary: root != "" && isTempWorkspace(root)}
	if root != "" {
		if rel, err := filepath.Rel(root, envPath); err == nil && !outsideRel(rel) {
			out.Path = filepath.ToSlash(rel)
		}
	}
	if env != nil {
		out.Name = env.Name
	}
	if out.Name == "" {
		out.Name = strings.TrimSuffix(filepath.Base(envPath), filepath.Ext(envPath))
	}
	return out
}

// runOutcome says how a finished run is logged, and why when it sent nothing.
func runOutcome(r *scenario.Result, cancelled bool) (status, notRun string) {
	switch {
	case r.SetupError != "":
		return history.RunNotRun, notRunSetupFailed
	case r.NothingChecked():
		return history.RunNotRun, notRunAllSkipped
	case cancelled:
		// the request that Cancel cut off did not fail on its own
		for _, step := range r.Steps {
			if !step.Passed && !step.Skipped && !strings.Contains(step.Error, context.Canceled.Error()) {
				return history.RunFailed, ""
			}
		}
		return history.RunStopped, ""
	case r.Passed:
		return history.RunPassed, ""
	}
	return history.RunFailed, ""
}

// hideSecretValues masks the known secret values, also as they appear escaped in an address.
// Variable names that contain one stay readable.
func hideSecretValues(text string, secrets, names []string) string {
	var forms []string
	for _, secret := range secrets {
		if secret != "" {
			forms = append(forms, secret, url.QueryEscape(secret), url.PathEscape(secret))
		}
	}
	return redact.HideValues(text, forms, names, masked)
}

// runTargets lists the distinct scheme://host:port requests were sent to: no user, path or query.
func runTargets(r *scenario.Result) []string {
	var out []string
	seen := map[string]bool{}
	for _, step := range r.Steps {
		if step.Skipped || step.Request == nil || step.Attempts == 0 {
			continue
		}
		u, err := url.Parse(step.Request.URL)
		if err != nil || u.Scheme == "" || u.Host == "" {
			continue
		}
		target := u.Scheme + "://" + u.Host
		for _, secret := range r.Secrets {
			// host names ignore case, so a secret inside one does too
			if secret != "" && strings.Contains(strings.ToLower(u.Host), strings.ToLower(secret)) {
				target = "[redacted]"
			}
		}
		if !seen[target] && len(out) < maxLoggedTargets {
			seen[target] = true
			out = append(out, target)
		}
	}
	return out
}

func openRunLog() (*history.Store, error) {
	dbPath, err := history.DefaultPath()
	if err != nil {
		return nil, err
	}
	return history.Open(dbPath)
}

// runMarker returns the marker for "changed since that run", or nil: without it no change is
// claimed.
func runMarker() *history.Marker {
	dbPath, err := history.DefaultPath()
	if err != nil {
		return nil
	}
	m, err := history.OpenMarker(filepath.Join(filepath.Dir(dbPath), "history.key"))
	if err != nil {
		return nil
	}
	return m
}

// logRun appends rec to the run log. It returns the entry's ID, or 0, and what to tell the person
// about the run. Errors are silently discarded so a broken database never blocks scenario output.
func (s *ScenarioService) logRun(rec history.ScenarioRunRecord) (int64, []string) {
	store, err := openRunLog()
	if err != nil {
		return 0, nil
	}
	defer store.Close()
	rec.WorkspacePath = s.workspace.workspacePath
	rec.Passed = rec.Status == history.RunPassed
	id, err := store.RecordScenarioRun(rec)
	if err != nil {
		return 0, nil
	}
	runs, err := store.ScenarioRunsOf(rec.WorkspacePath, rec.ScenarioPath)
	if err != nil {
		return id, nil
	}
	rec.ID, rec.ExecutedAt = id, time.Now()
	var notes []string
	for _, n := range history.NotesFor(runs, id) {
		notes = append(notes, n.Message(rec))
	}
	return id, notes
}

// GetScenarioRunHistory returns recent scenario runs for the current workspace.
func (s *ScenarioService) GetScenarioRunHistory(limit int) []ScenarioRunEntryIO {
	if limit <= 0 {
		limit = 100
	}
	store, err := openRunLog()
	if err != nil {
		return nil
	}
	defer store.Close()

	records, err := store.RecentScenarioRuns(s.workspace.workspacePath, limit)
	if err != nil {
		return nil
	}
	out := make([]ScenarioRunEntryIO, len(records))
	for i, r := range records {
		steps := make([]StepRunEntryIO, len(r.Steps))
		for j, sr := range r.Steps {
			steps[j] = StepRunEntryIO{
				Label:      sr.Label,
				Passed:     sr.Passed,
				Skipped:    sr.Skipped,
				StatusCode: sr.StatusCode,
				DurationMs: sr.DurationMs,
				Error:      sr.Error,
			}
		}
		out[i] = ScenarioRunEntryIO{
			ID:           r.ID,
			ExecutedAt:   r.ExecutedAt.Format(time.RFC3339),
			ScenarioPath: r.ScenarioPath,
			Title:        r.Title,
			Passed:       r.Passed,
			Status:       r.Outcome(),
			NotRunReason: r.NotRunReason,
			Environment:  runEnvironmentIO(r.Environment),
			Targets:      r.Targets,
			FromStep:     r.FromStep,
			Cancelled:    r.Cancelled,
			Seed:         r.Seed,
			DurationMs:   r.DurationMs,
			StepTotal:    r.StepTotal,
			StepPassed:   r.StepPassed,
			StepFailed:   r.StepFailed,
			StepSkipped:  r.StepSkipped,
			Steps:        steps,
		}
	}
	return out
}
