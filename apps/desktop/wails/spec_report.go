package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/redact"
	"github.com/fuvito/api-workbench/packages/core/reporting"
	"github.com/fuvito/api-workbench/packages/core/serialization"
	"github.com/fuvito/api-workbench/packages/core/startspec"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// maxSpecItems is how many findings of one check the page lists; the downloaded report has all.
const maxSpecItems = 100

// SpecSourceIO names a spec: a file of the workspace, or the one a saved scenario names.
type SpecSourceIO struct {
	SpecPath     string `json:"specPath"`
	ScenarioPath string `json:"scenarioPath"`
}

type SpecReportIO struct {
	Source   string        `json:"source"`
	Loads    bool          `json:"loads"`
	Errors   int           `json:"errors"`
	Warnings int           `json:"warnings"`
	Possible int           `json:"possible"`
	Groups   []SpecGroupIO `json:"groups"`
	Error    string        `json:"error,omitempty"`
}

type SpecGroupIO struct {
	Check    string       `json:"check"`
	Title    string       `json:"title"`
	Severity string       `json:"severity"`
	Why      string       `json:"why"`
	Fix      string       `json:"fix"`
	Total    int          `json:"total"`
	Items    []SpecItemIO `json:"items"`
}

type SpecItemIO struct {
	What string `json:"what"`
	Fix  string `json:"fix"`
	Line int    `json:"line"`
}

// maxReportBytes is far above any published spec; GitHub's is about 15 MB.
const maxReportBytes = 64 << 20

type PickedSpecIO struct {
	Path  string `json:"path"`
	Error string `json:"error,omitempty"`
}

type shownSpec struct {
	source SpecSourceIO
	name   string
	report *openapi.Report
}

func (s *ConformanceService) inspect(source SpecSourceIO) (string, *openapi.Report, error) {
	if source.ScenarioPath == "" {
		if source.SpecPath == "" {
			return "", nil, fmt.Errorf("choose a spec")
		}
		path := strings.TrimSpace(source.SpecPath)
		address := strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://")
		if !address && !s.wasPicked(path) {
			if err := s.insideWorkspace("spec", path); err != nil {
				return "", nil, fmt.Errorf("%w, or choose it with Browse", err)
			}
		}
		read, err := startspec.ReadUpTo(s.ctx, path, maxReportBytes)
		if err != nil {
			return "", nil, fmt.Errorf("reading spec: %w", err)
		}
		report := openapi.Inspect(read.Data, read.Format)
		name := filepath.Base(path)
		if address {
			name = redact.Credentials(path)
		}
		return name, &report, nil
	}
	// the spec a scenario names is read as a run of that scenario reads it
	if err := s.insideWorkspace("scenario", source.ScenarioPath); err != nil {
		return "", nil, err
	}
	data, err := os.ReadFile(source.ScenarioPath)
	if err != nil {
		return "", nil, fmt.Errorf("reading the scenario: %w", err)
	}
	sc, err := serialization.ParseScenarioFile(data, filepath.Base(source.ScenarioPath))
	if err != nil {
		return "", nil, fmt.Errorf("reading the scenario: %w", err)
	}
	if strings.TrimSpace(sc.SpecFile) == "" {
		return "", nil, fmt.Errorf("the saved scenario names no spec")
	}
	spec, format, err := loadSpecBytes(sc.SpecFile, filepath.Dir(source.ScenarioPath))
	if err != nil {
		return "", nil, fmt.Errorf("reading specFile %q: %w", redact.Credentials(sc.SpecFile), err)
	}
	report := openapi.Inspect(spec, format)
	return redact.Credentials(sc.SpecFile), &report, nil
}

// PickSpecFile lets the user choose any file to report on. Only a file chosen here, or one inside
// the workspace, is read. An empty Path with no Error means the user cancelled.
func (s *ConformanceService) PickSpecFile() PickedSpecIO {
	path, err := s.pickFile()
	if err != nil {
		return PickedSpecIO{Error: err.Error()}
	}
	if path != "" {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.picked == nil {
			s.picked = map[string]bool{}
		}
		s.picked[path] = true
	}
	return PickedSpecIO{Path: path}
}

func (s *ConformanceService) openSpecDialog() (string, error) {
	return runtime.OpenFileDialog(s.ctx, runtime.OpenDialogOptions{
		Title: "Choose an OpenAPI spec",
		Filters: []runtime.FileFilter{
			{DisplayName: "YAML / JSON (*.yaml, *.yml, *.json)", Pattern: "*.yaml;*.yml;*.json"},
			{DisplayName: "All Files (*.*)", Pattern: "*.*"},
		},
	})
}

func (s *ConformanceService) wasPicked(path string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.picked[path]
}

// SpecReport tells everything that can be told about a spec, also one that is refused (the same
// findings as clrsig validate --spec).
func (s *ConformanceService) SpecReport(source SpecSourceIO) SpecReportIO {
	name, report, err := s.inspect(source)
	s.mu.Lock()
	s.shown = shownSpec{source: source, name: name, report: report}
	s.mu.Unlock()
	if err != nil {
		return SpecReportIO{Error: redact.Credentials(err.Error()), Groups: []SpecGroupIO{}}
	}
	out := SpecReportIO{Source: name, Loads: report.Loads, Groups: []SpecGroupIO{}}
	out.Errors, out.Warnings = report.Counts()
	out.Possible = report.Possible()
	for _, g := range report.Groups() {
		group := SpecGroupIO{Check: g.Check, Severity: g.Severity, Why: g.Why, Fix: g.Fix, Total: len(g.Issues), Items: []SpecItemIO{}}
		if c, ok := checks.ByID(g.Check); ok {
			group.Title = c.Title
		}
		for _, i := range g.Issues[:min(len(g.Issues), maxSpecItems)] {
			group.Items = append(group.Items, SpecItemIO{What: i.What, Fix: i.Fix, Line: i.Line})
		}
		out.Groups = append(out.Groups, group)
	}
	return out
}

// ExportSpecReport renders the whole report as html or markdown.
func (s *ConformanceService) ExportSpecReport(source SpecSourceIO, format string) RunReportIO {
	// what is downloaded is what is shown: the spec is not read or fetched again
	s.mu.Lock()
	shown := s.shown
	s.mu.Unlock()
	name, report, err := shown.name, shown.report, error(nil)
	if shown.source != source || report == nil {
		name, report, err = s.inspect(source)
	}
	if err != nil {
		return RunReportIO{Error: redact.Credentials(err.Error())}
	}
	switch format {
	case "html":
		page, err := reporting.SpecHTML(name, report)
		if err != nil {
			return RunReportIO{Error: fmt.Sprintf("generating the report: %v", err)}
		}
		return RunReportIO{Content: string(page)}
	case "markdown":
		return RunReportIO{Content: string(reporting.SpecMarkdown(name, report))}
	}
	return RunReportIO{Error: fmt.Sprintf("unknown report format %q (use html or markdown)", format)}
}
