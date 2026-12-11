package serialization

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"gopkg.in/yaml.v3"
)

// ScenarioFile is the on-disk representation of a Scenario.
type ScenarioFile struct {
	SchemaVersion string            `yaml:"schemaVersion" json:"schemaVersion"`
	Title         string            `yaml:"title,omitempty" json:"title,omitempty"`
	Description   string            `yaml:"description,omitempty" json:"description,omitempty"`
	SpecFile      string            `yaml:"specFile,omitempty" json:"specFile,omitempty"`
	Variables     []EnvVar          `yaml:"variables,omitempty" json:"variables,omitempty"`
	Steps         []StepFile        `yaml:"steps" json:"steps"`
	Extensions    domain.Extensions `yaml:"-" json:"-"`
}

type RetryPolicyFile struct {
	MaxAttempts int               `yaml:"maxAttempts" json:"maxAttempts"`
	DelayMs     int               `yaml:"delayMs,omitempty" json:"delayMs,omitempty"`
	Extensions  domain.Extensions `yaml:"-" json:"-"`
}

type StepFile struct {
	Label        string            `yaml:"label,omitempty" json:"label,omitempty"`
	Notes        string            `yaml:"notes,omitempty" json:"notes,omitempty"`
	Disabled     bool              `yaml:"disabled,omitempty" json:"disabled,omitempty"`
	RequestRef   string            `yaml:"requestRef,omitempty" json:"requestRef,omitempty"`
	Request      *RequestFile      `yaml:"request,omitempty" json:"request,omitempty"`
	Assertions   []AssertionFile   `yaml:"assertions,omitempty" json:"assertions,omitempty"`
	Extractions  []ExtractionFile  `yaml:"extractions,omitempty" json:"extractions,omitempty"`
	FailPolicy   string            `yaml:"failPolicy,omitempty" json:"failPolicy,omitempty"`
	TimeoutMs    int               `yaml:"timeoutMs,omitempty" json:"timeoutMs,omitempty"`
	Retry        *RetryPolicyFile  `yaml:"retry,omitempty" json:"retry,omitempty"`
	ValidateSpec *bool             `yaml:"validateSpec,omitempty" json:"validateSpec,omitempty"`
	Extensions   domain.Extensions `yaml:"-" json:"-"`
}

type AssertionFile struct {
	Type       string            `yaml:"type" json:"type"`
	Name       string            `yaml:"name,omitempty" json:"name,omitempty"`
	Path       string            `yaml:"path,omitempty" json:"path,omitempty"`
	Operator   string            `yaml:"operator,omitempty" json:"operator,omitempty"`
	Expected   any               `yaml:"expected" json:"expected"`
	Schema     string            `yaml:"schema,omitempty" json:"schema,omitempty"`
	Extensions domain.Extensions `yaml:"-" json:"-"`
}

type ExtractionFile struct {
	Name       string            `yaml:"name" json:"name"`
	Source     string            `yaml:"source" json:"source"`
	Path       string            `yaml:"path,omitempty" json:"path,omitempty"`
	Extensions domain.Extensions `yaml:"-" json:"-"`
}

// ParseScenario decodes a scenario file from YAML or JSON bytes.
func ParseScenario(data []byte, format string) (*domain.Scenario, error) {
	var sf ScenarioFile
	switch strings.ToLower(format) {
	case "yaml", "yml":
		if err := yaml.Unmarshal(data, &sf); err != nil {
			return nil, fmt.Errorf("parsing yaml: %w", err)
		}
	case "json":
		if err := json.Unmarshal(data, &sf); err != nil {
			return nil, fmt.Errorf("parsing json: %w", err)
		}
		if err := exactExpected(data, &sf); err != nil {
			return nil, fmt.Errorf("parsing json: %w", err)
		}
	default:
		return nil, fmt.Errorf("unknown format %q", format)
	}
	if err := checkSchemaVersion(sf.SchemaVersion); err != nil {
		return nil, err
	}
	if err := checkKeys(data, format, sf); err != nil {
		return nil, err
	}
	if err := readExtensions(data, format, &sf); err != nil {
		return nil, err
	}
	return scenarioFileToDomain(&sf)
}

// ParseScenarioFile detects format from the file extension.
func ParseScenarioFile(data []byte, filename string) (*domain.Scenario, error) {
	ext := strings.TrimPrefix(filepath.Ext(filename), ".")
	return ParseScenario(data, ext)
}

// WriteScenario encodes a domain.Scenario to YAML or JSON.
func WriteScenario(s *domain.Scenario, format string) ([]byte, error) {
	sf := scenarioDomainToFile(s)
	return marshalFile(sf, format)
}

func scenarioFileToDomain(sf *ScenarioFile) (*domain.Scenario, error) {
	if err := checkSchemaVersion(sf.SchemaVersion); err != nil {
		return nil, err
	}
	s := &domain.Scenario{
		SchemaVersion: sf.SchemaVersion,
		Title:         sf.Title,
		Extensions:    sf.Extensions,
		Description:   sf.Description,
		SpecFile:      sf.SpecFile,
		Variables:     envVarsToDomain(sf.Variables),
	}
	for _, step := range sf.Steps {
		ds, err := stepFileToDomain(&step)
		if err != nil {
			return nil, fmt.Errorf("step %q: %w", step.Label, err)
		}
		s.Steps = append(s.Steps, *ds)
	}
	return s, nil
}

func stepFileToDomain(sf *StepFile) (*domain.ScenarioStep, error) {
	step := &domain.ScenarioStep{
		Label:        sf.Label,
		Notes:        sf.Notes,
		Disabled:     sf.Disabled,
		RequestRef:   sf.RequestRef,
		FailPolicy:   domain.FailPolicy(sf.FailPolicy),
		TimeoutMs:    sf.TimeoutMs,
		ValidateSpec: sf.ValidateSpec,
		Extensions:   sf.Extensions,
	}
	if sf.Retry != nil && sf.Retry.MaxAttempts > 0 {
		step.Retry = &domain.RetryPolicy{
			MaxAttempts: sf.Retry.MaxAttempts,
			Delay:       time.Duration(sf.Retry.DelayMs) * time.Millisecond,
			Extensions:  sf.Retry.Extensions,
		}
	}
	if sf.Request != nil {
		req, err := requestFileToDomain(sf.Request)
		if err != nil {
			return nil, err
		}
		step.Request = req
	}
	for _, a := range sf.Assertions {
		step.Assertions = append(step.Assertions, domain.Assertion{
			Type:     domain.AssertionType(a.Type),
			Name:     a.Name,
			Path:     a.Path,
			Operator: domain.Operator(a.Operator),
			Expected: a.Expected,
			Schema:   a.Schema,

			Extensions: a.Extensions,
		})
	}
	for _, e := range sf.Extractions {
		step.Extractions = append(step.Extractions, domain.Extraction{
			Name:   e.Name,
			Source: domain.ExtractionSource(e.Source),
			Path:   e.Path,

			Extensions: e.Extensions,
		})
	}
	return step, nil
}

func scenarioDomainToFile(s *domain.Scenario) *ScenarioFile {
	sf := &ScenarioFile{
		SchemaVersion: "1",
		Title:         s.Title,
		Extensions:    s.Extensions,
		Description:   s.Description,
		SpecFile:      s.SpecFile,
		Variables:     envVarsToFile(s.Variables),
	}
	for _, step := range s.Steps {
		sf.Steps = append(sf.Steps, stepDomainToFile(&step))
	}
	return sf
}

func envVarsToDomain(vars []EnvVar) []domain.EnvironmentVariable {
	var out []domain.EnvironmentVariable
	for _, v := range vars {
		out = append(out, domain.EnvironmentVariable{Name: v.Name, Value: v.Value, Secret: v.Secret, Extensions: v.Extensions})
	}
	return out
}

func envVarsToFile(vars []domain.EnvironmentVariable) []EnvVar {
	var out []EnvVar
	for _, v := range vars {
		out = append(out, EnvVar{Name: v.Name, Value: v.Value, Secret: v.Secret, Extensions: v.Extensions})
	}
	return out
}

func stepDomainToFile(step *domain.ScenarioStep) StepFile {
	sf := StepFile{
		Label:        step.Label,
		Notes:        step.Notes,
		Disabled:     step.Disabled,
		RequestRef:   step.RequestRef,
		FailPolicy:   string(step.FailPolicy),
		TimeoutMs:    step.TimeoutMs,
		ValidateSpec: step.ValidateSpec,
		Extensions:   step.Extensions,
	}
	if step.Retry != nil && step.Retry.MaxAttempts > 0 {
		sf.Retry = &RetryPolicyFile{
			MaxAttempts: step.Retry.MaxAttempts,
			DelayMs:     int(step.Retry.Delay.Milliseconds()),
			Extensions:  step.Retry.Extensions,
		}
	}
	if step.Request != nil {
		sf.Request = requestDomainToFile(step.Request)
	}
	for _, a := range step.Assertions {
		sf.Assertions = append(sf.Assertions, AssertionFile{
			Type:     string(a.Type),
			Name:     a.Name,
			Path:     a.Path,
			Operator: string(a.Operator),
			Expected: a.Expected,
			Schema:   a.Schema,

			Extensions: a.Extensions,
		})
	}
	for _, e := range step.Extractions {
		sf.Extractions = append(sf.Extractions, ExtractionFile{
			Name:   e.Name,
			Source: string(e.Source),
			Path:   e.Path,

			Extensions: e.Extensions,
		})
	}
	return sf
}
