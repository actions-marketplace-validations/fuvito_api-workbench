package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/fuvito/api-workbench/packages/core/coverage"
	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/reporting"
	"github.com/fuvito/api-workbench/packages/core/scenario"
	"github.com/fuvito/api-workbench/packages/core/serialization"
	"github.com/fuvito/api-workbench/packages/core/telemetry"
	"github.com/fuvito/api-workbench/packages/core/variables"
)

type runOptions struct {
	envFile       string
	format        string
	outputFile    string
	timeoutMs     int
	specFile      string
	showCoverage  bool
	workspacePath string
	failFast      bool
	noRecursive   bool
	vars          []string
	reports       []string
	showExtracted bool
	seed          int64

	engine *variables.Engine // set by runScenarios: the run's seeded generator
}

// scenarioRun is one executed scenario.
type scenarioRun struct {
	path   string
	result *scenario.Result
	cov    *openapi.ScenarioCoverageResult
	// specRef is the spec as written (the --spec value or the scenario's specFile:). It is the
	// key coverage accumulates under.
	specRef string
}

func runCmd() *cobra.Command {
	var o runOptions

	cmd := &cobra.Command{
		Use:   "run <scenario-file-or-folder>...",
		Short: "Execute scenarios and report results",
		Long: `Run one scenario file, or several: pass any number of files and folders.

A folder runs every scenario in it and, unless --no-recursive is given, in its sub-folders.
Files in a folder that are not scenarios (environments, requests, specs) are skipped and listed.
All scenarios are read before any request is sent; if one cannot be read, nothing runs.

With several scenarios you get one combined report and one exit code.

Exit codes:
  0  every scenario passed
  1  at least one scenario failed
  2  a file or a spec could not be read or parsed (nothing is run), nothing was found, or a
     configuration error`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			args, err := applyProjectConfig(cmd, args)
			if err != nil {
				return err
			}
			if len(args) == 0 {
				return fmt.Errorf("run needs a scenario file or folder: pass one, or set run.scenarios in a clrsig.yaml")
			}
			return runScenarios(cmd, args, o)
		},
	}

	cmd.Flags().StringVarP(&o.envFile, "env", "e", "", "Path to environment file (YAML or JSON)")
	cmd.Flags().StringVarP(&o.format, "format", "f", "text", formatUsage+", or github (workflow commands that annotate a pull request, on the line of each failed step)")
	cmd.Flags().StringVarP(&o.outputFile, "output", "o", "", "Write report to file (parent directories created automatically)")
	cmd.Flags().IntVar(&o.timeoutMs, "timeout", 0, "Global step timeout in milliseconds (overrides per-step timeout, 0 = use per-step value)")
	cmd.Flags().StringVarP(&o.specFile, "spec", "s", "", "OpenAPI spec file or URL (overrides specFile: in scenario)")
	cmd.Flags().BoolVar(&o.showCoverage, "coverage", false, "Report which spec operations were exercised (requires --spec or specFile: in scenario)")
	cmd.Flags().StringVarP(&o.workspacePath, "workspace", "w", "", "Workspace directory to accumulate coverage into")
	cmd.Flags().StringArrayVar(&o.reports, "report", nil, "Also write a report to a file: format=file, for example junit=reports/run.xml (repeatable)")
	cmd.Flags().StringArrayVar(&o.vars, "var", nil, "Set or override an environment variable for this run: name=value (repeatable)")
	cmd.Flags().BoolVar(&o.showExtracted, "show-extracted", false, "Show extracted values whose names look secret (tokens, passwords, keys); secret environment values are always hidden")
	cmd.Flags().Int64Var(&o.seed, "seed", 0, "Seed for random and dynamic values ({{$randomInt}}, {{$guid}}, …); default: random, printed in the report (or set CLRSIG_SEED)")
	cmd.Flags().BoolVar(&o.failFast, "fail-fast", false, "Stop after the first scenario that fails")
	cmd.Flags().BoolVar(&o.noRecursive, "no-recursive", false, "Only look at the top level of each folder, not its sub-folders")

	return cmd
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func runScenarios(cmd *cobra.Command, args []string, o runOptions) error {
	start := time.Now()

	plan, err := planReportsWith([]string{"github"}, o.format, o.reports, o.outputFile)
	if err != nil {
		return err
	}

	// One file keeps the exact behaviour and output it always had.
	singleFile := len(args) == 1 && !isDir(args[0])

	paths := args
	if !singleFile {
		found, err := scenario.Discover(args, !o.noRecursive)
		if err != nil {
			return err
		}
		paths = found.Files
		if n := len(found.Skipped); n > 0 {
			fmt.Fprintf(cmd.ErrOrStderr(), "note: skipped %d file%s that %s not scenarios: %s\n",
				n, plural(n), map[bool]string{true: "is", false: "are"}[n == 1], listNames(found.Skipped, 5))
		}
	}

	// Read every scenario before sending a single request.
	scenarios := make([]*domain.Scenario, len(paths))
	var problems []string
	for i, p := range paths {
		s, err := loadScenario(p, o.timeoutMs)
		if err == nil {
			if issues := scenario.ScenarioLevel(scenario.CheckDynamic(s)); len(issues) > 0 {
				msgs := make([]string, len(issues))
				for j, iss := range issues {
					msgs[j] = iss.String()
				}
				err = fmt.Errorf("%s", strings.Join(msgs, "; "))
			}
		}
		if err != nil {
			if singleFile {
				return err
			}
			problems = append(problems, fmt.Sprintf("%s: %v", p, err))
			continue
		}
		scenarios[i] = s
	}
	if len(problems) > 0 {
		return fmt.Errorf("%d scenario file%s could not be loaded, so nothing was run:\n  %s",
			len(problems), plural(len(problems)), strings.Join(problems, "\n  "))
	}

	env, err := loadRunEnvironment(o.envFile)
	if err != nil {
		return err
	}
	if env, err = finishEnvironment(cmd, env, o.vars); err != nil {
		return err
	}
	o.engine, env, err = prepareDynamic(cmd, env, o.seed)
	if err != nil {
		return err
	}

	// Every spec is read before a single request is sent, as the scenarios are.
	loader := newSpecLoader()
	var specProblems []string
	for i, p := range paths {
		_, loadSrc, _ := scenarioSpec(p, scenarios[i], o.specFile)
		if _, err := loader.load(loadSrc, filepath.Dir(p)); err != nil && !slices.Contains(specProblems, err.Error()) {
			specProblems = append(specProblems, err.Error())
		}
	}
	if len(specProblems) > 0 {
		return unusableSpecs(specProblems)
	}

	var runs []*scenarioRun
	keys := seedKeys(paths, scenarios)
	for i, p := range paths {
		r := executeScenario(cmd, p, keys[i], scenarios[i], env, loader, o)
		runs = append(runs, r)
		if o.failFast && !r.result.Passed {
			if left := len(paths) - i - 1; left > 0 {
				fmt.Fprintf(cmd.ErrOrStderr(), "note: stopped after the first failure (--fail-fast); %d scenario%s not run\n", left, plural(left))
			}
			break
		}
	}

	total := time.Since(start)
	err = plan.emit(cmd, o.outputFile, func(format string) ([]byte, error) {
		if singleFile {
			return singleReport(runs[0], o, format)
		}
		return combinedReport(runTitle(args), runs, o, total, format)
	})
	if err != nil {
		return err
	}

	allPassed, steps, asserts := true, 0, 0
	for _, r := range runs {
		allPassed = allPassed && r.result.Passed
		p, f, _ := r.result.Counts()
		steps += p + f
		a, _ := r.result.AssertionCounts()
		asserts += a
	}
	telResult := "pass"
	if !allPassed {
		telResult = "fail"
	}
	newTelemetryClient().Record(telemetry.Event{
		Command:        "run",
		Result:         telResult,
		DurationMs:     time.Since(start).Milliseconds(),
		StepCount:      steps,
		AssertionCount: asserts,
	})
	if !allPassed {
		return &exitError{1}
	}
	return nil
}

func loadScenario(path string, timeoutMs int) (*domain.Scenario, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading scenario: %w", err)
	}
	s, err := serialization.ParseScenarioFile(data, path)
	if err != nil {
		return nil, fmt.Errorf("parsing scenario: %w", err)
	}
	if timeoutMs > 0 {
		for i := range s.Steps {
			s.Steps[i].TimeoutMs = timeoutMs
		}
	}
	return s, nil
}

func loadRunEnvironment(envFile string) (*domain.Environment, error) {
	if envFile == "" {
		return nil, nil
	}
	envData, err := os.ReadFile(envFile)
	if err != nil {
		return nil, fmt.Errorf("reading environment: %w", err)
	}
	env, err := serialization.ParseEnvironmentFile(envData, envFile)
	if err != nil {
		return nil, fmt.Errorf("parsing environment: %w", err)
	}
	return env, nil
}

// scenarioSpec says which spec a scenario is checked against: --spec, which is relative to the
// current directory, or else the specFile: of the scenario, which is relative to the scenario file.
// ref stays as written; coverage works out which file it means from base.
func scenarioSpec(scenarioPath string, s *domain.Scenario, specFlag string) (ref, loadSrc, base string) {
	if specFlag != "" {
		return specFlag, cwdSpecPath(specFlag), "."
	}
	return s.SpecFile, s.SpecFile, filepath.Dir(scenarioPath)
}

// executeScenario runs one scenario, computes its spec coverage and, with --workspace,
// accumulates that coverage.
func executeScenario(cmd *cobra.Command, scenarioPath, seedKey string, s *domain.Scenario, env *domain.Environment, loader *specLoader, o runOptions) *scenarioRun {
	specRef, loadSrc, specBase := scenarioSpec(scenarioPath, s, o.specFile)
	loadedSpec, _ := loader.load(loadSrc, filepath.Dir(scenarioPath)) // read before the first request
	runner := newScenarioRunner(loadedSpec).WithEngine(o.engine, seedKey)

	// Steps that use requestRef need their request files loaded first. Look next to the
	// scenario, then in the requests/ folder beside its scenarios/ folder, then in the
	// workspace's requests/ folder when --workspace is given.
	refDirs := requestRefDirs(scenarioPath)
	if o.workspacePath != "" {
		refDirs = append(refDirs, filepath.Join(o.workspacePath, "requests"))
	}
	for _, ref := range scenario.ResolveRequestRefs(s, refDirs...) {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: requestRef %q could not be loaded\n", ref)
	}
	result := runner.Run(context.Background(), s, env)
	result.RevealExtracted = o.showExtracted
	result.ToolVersion = version

	var cov *openapi.ScenarioCoverageResult
	if loadedSpec != nil && (o.showCoverage || o.workspacePath != "") {
		cov = loadedSpec.ScenarioCoverage(executedRequests(result))
	} else if o.showCoverage && loadedSpec == nil {
		fmt.Fprintln(cmd.ErrOrStderr(), "warning: --coverage requires a spec (use --spec or add specFile: to the scenario)")
	}

	// a run that sent nothing says nothing about the spec, so it is not counted in its coverage
	if o.workspacePath != "" && loadedSpec != nil && cov != nil && !result.NothingChecked() {
		accumulateCoverage(cmd, o.workspacePath, specRef, specBase, result, cov)
	}
	return &scenarioRun{path: scenarioPath, result: result, cov: cov, specRef: specRef}
}

// executedRequests is what a scenario run sent and got answered, as coverage counts it.
func executedRequests(result *scenario.Result) []openapi.ExecutedRequest {
	var executed []openapi.ExecutedRequest
	for _, sr := range result.Steps {
		if sr.Request != nil && sr.Response != nil {
			executed = append(executed, openapi.ExecutedRequest{
				Method:     string(sr.Request.Method),
				URL:        sr.Request.URL,
				StatusCode: sr.Response.StatusCode,
				HadAuth:    sr.Request.Auth != nil,
				Passed:     sr.Passed,
				DurationMs: sr.Response.Duration.Milliseconds(),
			})
		}
	}
	return executed
}

func accumulateCoverage(cmd *cobra.Command, workspacePath, specRef, specBase string, result *scenario.Result, cov *openapi.ScenarioCoverageResult) {
	stored := coverage.Load(workspacePath, specRef, specBase)
	stored.TotalRuns++
	stored.LastRunAt = time.Now()
	if result.Passed {
		stored.PassedRuns++
	} else {
		stored.FailedRuns++
	}
	var exercised []string
	for _, op := range cov.Exercised {
		exercised = append(exercised, op.String())
	}
	stored.Exercised = coverage.MergeExercised(stored.Exercised, exercised)
	stored.TotalOps = cov.Total
	// Merge per-operation quality signals (status codes seen, auth presence).
	now := time.Now()
	if stored.OperationResults == nil {
		stored.OperationResults = make(map[string]coverage.OperationResult)
	}
	for _, er := range cov.ExercisedResults {
		prev := stored.OperationResults[er.String()]
		stored.OperationResults[er.String()] = coverage.OperationResult{
			LastPassed:        er.Passed,
			LastRunAt:         now,
			StatusCodes:       coverage.MergeStatusCodes(prev.StatusCodes, er.StatusCodes),
			HadAuth:           prev.HadAuth || er.HadAuth,
			LastDurationMs:    coverage.MergeDuration(prev, er.LastDurationMs, er.SlowestDurationMs),
			SlowestDurationMs: max(prev.SlowestDurationMs, er.SlowestDurationMs),
		}
	}
	if err := coverage.Save(workspacePath, stored); err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: could not save coverage: %v\n", err)
	}
}

func singleReport(r *scenarioRun, o runOptions, format string) ([]byte, error) {
	switch format {
	case "github":
		return []byte(reporting.RunGitHub(githubRuns([]*scenarioRun{r}))), nil
	case "markdown":
		var mdCov *openapi.ScenarioCoverageResult
		if o.showCoverage {
			mdCov = r.cov
		}
		return reporting.Markdown(r.result, mdCov), nil
	case "json":
		var b []byte
		var err error
		if r.cov != nil && o.showCoverage {
			b, err = reporting.JSONWithCoverage(r.result, r.cov)
		} else {
			b, err = reporting.JSON(r.result)
		}
		if err != nil {
			return nil, fmt.Errorf("generating JSON report: %w", err)
		}
		return append(b, '\n'), nil
	case "junit":
		b, err := reporting.JUnit(r.result)
		if err != nil {
			return nil, fmt.Errorf("generating JUnit report: %w", err)
		}
		return b, nil
	case "html":
		var htmlCov *openapi.ScenarioCoverageResult
		if o.showCoverage {
			htmlCov = r.cov
		}
		b, err := reporting.HTML(r.result, htmlCov)
		if err != nil {
			return nil, fmt.Errorf("generating HTML report: %w", err)
		}
		return b, nil
	}
	if r.cov != nil && o.showCoverage {
		return []byte(reporting.TextWithCoverage(r.result, r.cov)), nil
	}
	return []byte(reporting.Text(r.result)), nil
}

func combinedReport(title string, runs []*scenarioRun, o runOptions, total time.Duration, format string) ([]byte, error) {
	results := make([]*scenario.Result, len(runs))
	for i, r := range runs {
		results[i] = r.result
	}
	var cov []reporting.SpecCoverage
	if o.showCoverage {
		cov = groupCoverage(runs)
	}

	switch format {
	case "github":
		return []byte(reporting.RunGitHub(githubRuns(runs))), nil
	case "markdown":
		return reporting.MarkdownMulti(title, results, total, cov...), nil
	case "json":
		b, err := reporting.JSONMulti(title, results, cov, total)
		if err != nil {
			return nil, fmt.Errorf("generating JSON report: %w", err)
		}
		return b, nil
	case "junit":
		b, err := reporting.JUnitMulti(title, results)
		if err != nil {
			return nil, fmt.Errorf("generating JUnit report: %w", err)
		}
		return b, nil
	case "html":
		b, err := reporting.HTMLMulti(title, results, total, cov...)
		if err != nil {
			return nil, fmt.Errorf("generating HTML report: %w", err)
		}
		return b, nil
	}
	return []byte(reporting.TextMulti(title, results, cov, total)), nil
}

// groupCoverage merges the coverage of the scenarios that used the same spec, in the order the
// specs first appear.
func groupCoverage(runs []*scenarioRun) []reporting.SpecCoverage {
	var order []string
	groups := map[string][]*openapi.ScenarioCoverageResult{}
	for _, r := range runs {
		if r.cov == nil {
			continue
		}
		if _, seen := groups[r.specRef]; !seen {
			order = append(order, r.specRef)
		}
		groups[r.specRef] = append(groups[r.specRef], r.cov)
	}
	out := make([]reporting.SpecCoverage, 0, len(order))
	for _, ref := range order {
		out = append(out, reporting.SpecCoverage{Spec: ref, Result: reporting.MergeCoverage(groups[ref])})
	}
	return out
}

// runTitle names a combined report: the folder name when one folder was given, else "scenarios".
func runTitle(args []string) string {
	if len(args) == 1 && isDir(args[0]) {
		if abs, err := filepath.Abs(args[0]); err == nil {
			return filepath.Base(abs)
		}
	}
	return "scenarios"
}

func listNames(paths []string, max int) string {
	names := make([]string, 0, len(paths))
	for _, p := range paths {
		names = append(names, filepath.ToSlash(p))
	}
	if len(names) > max {
		return strings.Join(names[:max], ", ") + fmt.Sprintf(", and %d more", len(names)-max)
	}
	return strings.Join(names, ", ")
}

// expandScenarioArgs turns file and folder arguments into scenario files, the same way clrsig run
// does. When no argument is a folder the arguments are returned unchanged, so a missing file is
// still reported by the command that reads it.
func expandScenarioArgs(cmd *cobra.Command, args []string, noRecursive bool) ([]string, error) {
	anyDir := false
	for _, a := range args {
		if isDir(a) {
			anyDir = true
			break
		}
	}
	if !anyDir {
		return args, nil
	}
	found, err := scenario.Discover(args, !noRecursive)
	if err != nil {
		return nil, err
	}
	if n := len(found.Skipped); n > 0 {
		fmt.Fprintf(cmd.ErrOrStderr(), "note: skipped %d file%s that %s not scenarios: %s\n",
			n, plural(n), map[bool]string{true: "is", false: "are"}[n == 1], listNames(found.Skipped, 5))
	}
	return found.Files, nil
}

// seedKeys names each scenario for --seed. The random values of a scenario come from the seed and
// this key, so the key must not depend on how the file was spelled on the command line (relative,
// absolute, from another folder): the title is used, the file name without extension when there is
// none, and a second scenario with the same name is told apart by its position among them.
func seedKeys(paths []string, scenarios []*domain.Scenario) []string {
	keys := make([]string, len(paths))
	seen := map[string]int{}
	for i, p := range paths {
		key := strings.TrimSpace(scenarios[i].Title)
		if key == "" {
			base := filepath.Base(p)
			key = strings.TrimSuffix(base, filepath.Ext(base))
		}
		seen[key]++
		if n := seen[key]; n > 1 {
			key = fmt.Sprintf("%s#%d", key, n)
		}
		keys[i] = key
	}
	return keys
}
