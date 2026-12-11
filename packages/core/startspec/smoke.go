package startspec

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/conformance"
	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/importer"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/scaffold"
	"github.com/fuvito/api-workbench/packages/core/serialization"
	"github.com/fuvito/api-workbench/packages/core/variables"
)

// SmokeDir is where the smoke scenarios go.
const SmokeDir = "scenarios/smoke"

const localEnvironment = "environments/local.yaml"

const smokeDescription = "Made from the spec by Start from a spec. It sends only GET and HEAD requests to the server in the environment, " +
	"and checks the status the spec declares and the response against the spec. It does not cover writes, signing in, " +
	"or data passed from one request to the next, so a pass does not show that the API works as a whole. " +
	"Parameter values are the spec's examples: change one that your server does not have."

// LeftOut is an operation that got no smoke step, and why.
type LeftOut struct {
	Operation string
	Reason    string
}

// smoke adds one scenario per tag, with one step per GET or HEAD operation that can be sent with the
// values at hand and whose response can be checked against the spec.
func smoke(plan *Plan, spec *openapi.Spec, server, folder string) error {
	env, err := environmentFor(server, folder)
	if err != nil {
		return err
	}
	operations, err := openapi.SmokeOperations(spec, "{{baseUrl}}")
	if err != nil {
		return fmt.Errorf("no smoke scenarios could be made from the spec: %w", err)
	}
	tagged := slices.ContainsFunc(operations, func(o openapi.SmokeOperation) bool { return len(o.Tags) > 0 })

	var order []string
	groups := map[string]*domain.Scenario{}
	for _, op := range operations {
		name := string(op.Request.Method) + " " + op.Path
		reason := op.Refused
		if reason == "" {
			reason = notCheckable(spec, env, op)
		}
		if reason != "" {
			plan.LeftOut = append(plan.LeftOut, LeftOut{Operation: name, Reason: reason})
			continue
		}
		group := ""
		switch {
		case len(op.Tags) > 0:
			group = op.Tags[0]
		case tagged:
			group = "Other"
		}
		sc := groups[group]
		if sc == nil {
			title := "Smoke (read only)"
			if group != "" {
				title += ": " + group
			}
			sc = &domain.Scenario{SchemaVersion: "1", Title: title, Description: smokeDescription, SpecFile: "../../" + plan.Spec}
			groups[group] = sc
			order = append(order, group)
		}
		sc.Steps = append(sc.Steps, domain.ScenarioStep{
			Label:      name,
			Request:    op.Request,
			Assertions: []domain.Assertion{statusAssertion(op.Success)},
			// the reads do not depend on each other: one failure must not hide the rest
			FailPolicy: domain.FailPolicyContinue,
		})
		plan.SmokeSteps++
	}

	taken := map[string]bool{}
	for _, group := range order {
		data, err := serialization.WriteScenario(groups[group], "yaml")
		if err != nil {
			return fmt.Errorf("the smoke scenario %q cannot be written: %w", groups[group].Title, err)
		}
		stem := strings.Trim(importer.SanitizeDirName(group), "-")
		if stem == "" {
			stem = "smoke"
		}
		file := stem + ".yaml"
		for n := 2; taken[file]; n++ {
			file = fmt.Sprintf("%s-%d.yaml", stem, n)
		}
		taken[file] = true
		path := SmokeDir + "/" + file
		plan.Entries = append(plan.Entries, scaffold.Entry{Path: path, Content: string(data)})
		plan.Scenarios = append(plan.Scenarios, path)
	}
	if len(plan.Scenarios) > 0 {
		plan.Entries = slices.DeleteFunc(plan.Entries, func(e scaffold.Entry) bool { return e.Dir && e.Path == "scenarios" })
	}
	return nil
}

// environmentFor is the environment the scenarios will first run with: the folder's local one when it
// has one, since it is kept, otherwise the new one, which only knows the server.
func environmentFor(server, folder string) (*domain.Environment, error) {
	if folder != "" {
		data, err := os.ReadFile(filepath.Join(folder, filepath.FromSlash(localEnvironment)))
		switch {
		case err == nil:
			env, err := serialization.ParseEnvironmentFile(data, localEnvironment)
			if err != nil {
				return nil, fmt.Errorf("%s is in the folder and cannot be read: %w. Fix it, or make no smoke scenarios", localEnvironment, err)
			}
			return env, nil
		case !errors.Is(err, fs.ErrNotExist):
			return nil, fmt.Errorf("%s is in the folder and cannot be read: %w", localEnvironment, err)
		}
	}
	return &domain.Environment{SchemaVersion: "1", Name: "Local", Variables: []domain.EnvironmentVariable{{Name: "baseUrl", Value: server}}}, nil
}

// notCheckable says why a smoke step for op could not be sent, or its answer not compared with the spec.
func notCheckable(spec *openapi.Spec, env *domain.Environment, op openapi.SmokeOperation) string {
	missing, reason := conformance.Unsendable(env, op.GeneratedRequest)
	if reason != "" {
		names := make([]string, len(missing))
		for i, n := range missing {
			names[i] = "{{" + n + "}}"
		}
		if len(names) == 0 {
			return reason
		}
		signIn := conformance.CredentialNames(op.Request)
		if slices.ContainsFunc(missing, func(n string) bool { return slices.Contains(signIn, n) }) {
			return "needs sign-in: no value for " + strings.Join(names, ", ")
		}
		return "needs a value for " + strings.Join(names, ", ")
	}
	sent := variables.NewResolver(env).InterpolateRequest(op.Request)
	u, err := url.Parse(sent.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "the environment's baseUrl does not give a full address"
	}
	if matched, ok := spec.MatchedPath(string(sent.Method), u.Path); !ok || matched != op.Path {
		return "its response could not be matched to this operation of the spec (check the path in the server address, and the example values)"
	}
	return ""
}

func statusAssertion(success []string) domain.Assertion {
	if len(success) == 1 {
		if code, err := strconv.Atoi(success[0]); err == nil {
			return domain.Assertion{Type: domain.AssertionStatus, Expected: code}
		}
	}
	alternatives := make([]string, len(success))
	for i, s := range success {
		alternatives[i] = strings.ReplaceAll(s, "X", "[0-9]")
	}
	return domain.Assertion{Type: domain.AssertionStatus, Operator: domain.OperatorMatches, Expected: "^(" + strings.Join(alternatives, "|") + ")$"}
}
