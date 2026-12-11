package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/scenario"
	"github.com/fuvito/api-workbench/packages/core/serialization"
	"github.com/fuvito/api-workbench/packages/core/variables"
	"github.com/spf13/cobra"
)

// missingSpecFile reports a specFile that is not there. A scenario without one is valid; one that
// names a spec depends on it, and run refuses it. An address is not fetched: validate sends nothing.
func missingSpecFile(sc *domain.Scenario, dir string) (scenario.Issue, bool) {
	if sc.SpecFile == "" || strings.Contains(sc.SpecFile, "://") {
		return scenario.Issue{}, false
	}
	spec := sc.SpecFile
	if !filepath.IsAbs(spec) {
		spec = filepath.Join(dir, spec)
	}
	if _, err := os.Stat(spec); err == nil {
		return scenario.Issue{}, false
	}
	return scenario.Issue{Message: fmt.Sprintf("specFile %q does not exist (looked for %s): run refuses this scenario", sc.SpecFile, filepath.ToSlash(spec))}, true
}

func validateCmd() *cobra.Command {
	var format string
	var outputFile string
	var noRecursive bool
	var strict bool
	var envFile string
	var specFile string

	cmd := &cobra.Command{
		Use:   "validate <scenario-file-or-folder> [more...]",
		Short: "Check scenario files for errors without executing them",
		Long: `Check scenario files for mistakes without sending anything. Exit code 0: every file is valid; 1: a file has
errors; 2: a file could not be read.

With --strict, also report scenarios that are valid but weak, as warnings that fail the check:
  - a step that has no assertions and extracts nothing (it passes whenever the request is answered)
  - a value extracted by a step that no later step uses
  - with --env, a {{name}} that nothing defines (not a scenario variable, not extracted earlier, not in the environment)

With --spec <openapi-file>, also check the spec itself, before conformance results are read against it: an operation
without an operationId, a schema whose required lists a property it does not declare, an example or default that
does not fit its schema, two paths that differ only in a parameter name. A spec that is refused lists every fault found in one pass (there may
be more), each with the line where the faulty part starts. Errors fail the check; warnings are shown as notes and fail it only with --strict.
Possible problems (a component nothing refers to, a response without a schema, a secured operation without a 401
or 403) may or may not be errors and never fail it.
With --spec and no scenarios, --format html or markdown writes the report as a page to hand on. The scenarios are optional
when --spec is given.`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			named := len(args)
			args, err := applyProjectConfig(cmd, args)
			if err != nil {
				return err
			}
			if page := strings.ToLower(format); page == "html" || page == "markdown" {
				// a page is about the spec alone; scenarios a clrsig.yaml adds are left out of it
				if specFile == "" || named > 0 {
					return fmt.Errorf("--format %s writes the spec report: use it with --spec and no scenario files", page)
				}
				return writeSpecReport(cmd, specFile, page, outputFile, strict)
			}
			if len(args) == 0 && specFile == "" {
				return fmt.Errorf("validate needs a scenario file or folder (or --spec <openapi-file>): pass one, or set run.scenarios in a clrsig.yaml")
			}
			type result struct {
				path     string
				notes    []scenario.Issue
				issues   []scenario.Issue
				warnings []scenario.Issue
				err      error
				// spec: the report of the --spec document, which is listed in its own way
				spec *openapi.Report
				// unreadable: the file itself could not be read, which exits 2 rather than 1
				unreadable bool
			}
			var lintEnv *domain.Environment
			envProblems := false
			if strict && envFile != "" {
				envData, err := readNamedFile("environment file", envFile)
				if err != nil {
					return err
				}
				if lintEnv, err = serialization.ParseEnvironmentFile(envData, envFile); err != nil {
					return fmt.Errorf("parsing environment: %w", err)
				}
				for _, ref := range variables.MissingEnv(lintEnv) {
					fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s\n", variables.EnvRefMessage(ref))
					envProblems = true
				}
			}

			var files []string
			if len(args) > 0 {
				var err error
				if files, err = expandScenarioArgs(cmd, args, noRecursive); err != nil {
					return err
				}
			}

			results := make([]result, 0, len(files)+1)
			if specFile != "" {
				report, serr := inspectSpecFile(specFile)
				r := result{path: specFile, err: serr, spec: report}
				if report != nil {
					if report.LoadError != nil {
						r.err = fmt.Errorf("parsing spec: %w", report.LoadError)
					}
					for _, i := range report.Issues {
						issue := scenario.Issue{Message: specSentence(i)}
						switch {
						case i.Severity == openapi.SpecPossible:
							// listed from the report; it changes nothing
						case i.Severity == openapi.SpecError:
							r.issues = append(r.issues, issue)
						case strict:
							r.warnings = append(r.warnings, issue)
						default:
							r.notes = append(r.notes, issue)
						}
					}
				}
				results = append(results, r)
			}
			for _, path := range files {
				data, err := readNamedFile("scenario file", path)
				if err != nil {
					results = append(results, result{path: path, err: err, unreadable: true})
					continue
				}
				sc, err := serialization.ParseScenarioFile(data, path)
				if err != nil {
					results = append(results, result{path: path, err: fmt.Errorf("parse error: %w", err)})
					continue
				}
				r := result{path: path, issues: scenario.Validate(sc, filepath.Dir(path))}
				if missing, ok := missingSpecFile(sc, filepath.Dir(path)); ok {
					r.issues = append(r.issues, missing)
				}
				if strict {
					dir := filepath.Dir(path)
					scenario.ResolveRequestRefs(sc, dir, filepath.Join(dir, "..", "requests"))
					r.warnings = scenario.Lint(sc, scenario.LintOptions{Env: lintEnv})
				}
				results = append(results, r)
			}

			allValid := !envProblems
			for _, r := range results {
				if r.err != nil || len(r.issues) > 0 || len(r.warnings) > 0 {
					allValid = false
					break
				}
			}

			var reportBytes []byte
			switch strings.ToLower(format) {
			case "json":
				type jsonIssue struct {
					Step    int    `json:"step"`
					Name    string `json:"stepName,omitempty"`
					Message string `json:"message"`
					// the rest is only in the findings of the --spec document
					Check    string `json:"check,omitempty"`
					Severity string `json:"severity,omitempty"`
					Where    string `json:"where,omitempty"`
					Line     int    `json:"line,omitempty"`
					Why      string `json:"why,omitempty"`
					Fix      string `json:"fix,omitempty"`
				}
				type jsonResult struct {
					Path   string      `json:"path"`
					Valid  bool        `json:"valid"`
					Error  string      `json:"error,omitempty"`
					Issues []jsonIssue `json:"issues"`
					// Warnings are the findings of --strict; with --strict they make the file not valid.
					Warnings []jsonIssue `json:"warnings,omitempty"`
					// Notes are spec findings that do not fail the check without --strict.
					Notes []jsonIssue `json:"notes,omitempty"`
					// Possible are findings of the --spec document that may or may not be errors.
					Possible []jsonIssue `json:"possible,omitempty"`
					// Loads and SpecReportVersion are set for the --spec document.
					Loads             *bool  `json:"loads,omitempty"`
					SpecReportVersion string `json:"specReportVersion,omitempty"`
				}
				out := make([]jsonResult, 0, len(results))
				for _, r := range results {
					jr := jsonResult{Path: r.path, Valid: r.err == nil && len(r.issues) == 0 && len(r.warnings) == 0, Issues: []jsonIssue{}}
					if r.err != nil {
						jr.Error = r.err.Error()
					}
					if r.spec != nil {
						loads := r.spec.Loads
						jr.Loads, jr.SpecReportVersion = &loads, "1"
						for _, i := range r.spec.Issues {
							issue := jsonIssue{Message: specSentence(i) + " Why: " + i.Why + " Fix: " + i.Fix,
								Check: i.Check, Severity: i.Severity, Where: i.Where, Line: i.Line, Why: i.Why, Fix: i.Fix}
							switch {
							case i.Severity == openapi.SpecPossible:
								jr.Possible = append(jr.Possible, issue)
							case i.Severity == openapi.SpecError:
								jr.Issues = append(jr.Issues, issue)
							case strict:
								jr.Warnings = append(jr.Warnings, issue)
							default:
								jr.Notes = append(jr.Notes, issue)
							}
						}
						out = append(out, jr)
						continue
					}
					for _, iss := range r.issues {
						jr.Issues = append(jr.Issues, jsonIssue{Step: iss.Step, Name: iss.Name, Message: iss.Message})
					}
					for _, w := range r.warnings {
						jr.Warnings = append(jr.Warnings, jsonIssue{Step: w.Step, Name: w.Name, Message: w.Message})
					}
					for _, n := range r.notes {
						jr.Notes = append(jr.Notes, jsonIssue{Step: n.Step, Name: n.Name, Message: n.Message})
					}
					out = append(out, jr)
				}
				b, _ := json.MarshalIndent(out, "", "  ")
				reportBytes = append(b, '\n')

			default:
				var sb strings.Builder
				for _, r := range results {
					if r.err != nil {
						fmt.Fprintf(&sb, "%s\n  PARSE ERROR: %s\n", r.path, r.err)
						if r.spec != nil {
							writeSpecText(&sb, r.spec, strict)
						}
						sb.WriteByte('\n')
						continue
					}
					if r.spec != nil {
						if len(r.issues) == 0 && len(r.warnings) == 0 {
							fmt.Fprintf(&sb, "%s  OK\n", r.path)
						} else {
							fmt.Fprintf(&sb, "%s\n", r.path)
						}
						writeSpecText(&sb, r.spec, strict)
						sb.WriteByte('\n')
						continue
					}
					if len(r.issues) == 0 && len(r.warnings) == 0 {
						fmt.Fprintf(&sb, "%s  OK\n", r.path)
						for _, n := range r.notes {
							fmt.Fprintf(&sb, "  note: %s\n", n)
						}
					} else {
						fmt.Fprintf(&sb, "%s\n", r.path)
						for _, iss := range r.issues {
							fmt.Fprintf(&sb, "  %s\n", iss)
						}
						for _, w := range r.warnings {
							fmt.Fprintf(&sb, "  warning: %s\n", w)
						}
						for _, n := range r.notes {
							fmt.Fprintf(&sb, "  note: %s\n", n)
						}
						sb.WriteByte('\n')
					}
				}
				if len(results) > 1 {
					valid := 0
					for _, r := range results {
						if r.err == nil && len(r.issues) == 0 && len(r.warnings) == 0 {
							valid++
						}
					}
					fmt.Fprintf(&sb, "%d file(s) checked  %d valid  %d invalid\n",
						len(results), valid, len(results)-valid)
				}
				reportBytes = []byte(sb.String())
			}

			if outputFile != "" {
				if err := os.MkdirAll(filepath.Dir(outputFile), 0o755); err != nil {
					return fmt.Errorf("creating output directory: %w", err)
				}
				if err := os.WriteFile(outputFile, reportBytes, 0o644); err != nil {
					return fmt.Errorf("writing output file: %w", err)
				}
			} else {
				fmt.Fprint(cmd.OutOrStdout(), string(reportBytes))
			}

			for _, r := range results {
				if r.unreadable {
					return &exitError{2}
				}
			}
			if !allValid {
				return &exitError{1}
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&noRecursive, "no-recursive", false, "Only look at the top level of each folder, not its sub-folders")
	cmd.Flags().StringVar(&specFile, "spec", "", "Also check this OpenAPI spec itself (missing operationId, required properties that are not declared, examples and defaults that do not fit, paths that differ only in a parameter name); errors fail the check, warnings only with --strict")
	cmd.Flags().BoolVar(&strict, "strict", false, "Also report valid but weak scenarios (steps that check nothing, extractions nobody uses, with --env names nothing defines) as warnings that fail the check")
	cmd.Flags().StringVarP(&envFile, "env", "e", "", "With --strict: the environment the scenarios will run against, so names nothing defines can be found")
	cmd.Flags().StringVarP(&format, "format", "f", "text", "Output format: text or json; with --spec and no scenarios also html or markdown")
	cmd.Flags().StringVarP(&outputFile, "output", "o", "", "Write report to file (parent directories created automatically)")
	return cmd
}
