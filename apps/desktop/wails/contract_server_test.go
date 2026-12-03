package main

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/reporting"
	"github.com/fuvito/api-workbench/packages/core/scenario"
	"github.com/fuvito/api-workbench/packages/core/serialization"
)

// The real temporary workspace against the real server: everything passes in "before", and in
// "after" exactly the steps the design names fail. Nothing in the workspace names a spec.
func TestContractServerWorkspaceShowsWhatTheLaterReleaseBreaks(t *testing.T) {
	ws := &WorkspaceService{ctx: context.Background()}
	svc := NewContractServerService(ws)
	res := svc.OpenWorkspace()
	if res.Error != "" {
		t.Fatal(res.Error)
	}
	defer svc.Stop()
	dir := res.WorkspacePath
	if ws.workspacePath != dir || filepath.Base(ws.activeEnvPath) != "before.yaml" || ws.activeEnv == nil {
		t.Fatalf("opened %q with environment %q", ws.workspacePath, ws.activeEnvPath)
	}
	if !isTempWorkspace(dir) {
		t.Error("the workspace would be remembered as a recent one")
	}

	var files []string
	_ = filepath.WalkDir(dir, func(path string, e fs.DirEntry, _ error) error {
		if e.IsDir() {
			return nil
		}
		data, _ := os.ReadFile(path)
		if strings.Contains(string(data), "specFile") || strings.Contains(string(data), "CONTRACT_PORT") ||
			strings.Contains(string(data), "openapi:") {
			t.Errorf("%s names a spec or still holds the port placeholder", path)
		}
		if strings.Contains(filepath.ToSlash(path), "/scenarios/") {
			files = append(files, path)
		}
		return nil
	})
	if len(files) != 4 {
		t.Fatalf("scenarios: %v", files)
	}

	run := func(release string) (failed []string) {
		env, err := ws.loadEnvFile(filepath.Join(dir, "environments", release+".yaml"))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			data, _ := os.ReadFile(file)
			sc, err := serialization.ParseScenarioFile(data, file)
			if err != nil {
				t.Fatalf("%s: %v", file, err)
			}
			if issues := scenario.Validate(sc, filepath.Dir(file)); len(issues) > 0 {
				t.Fatalf("%s: %v", file, issues)
			}
			result := scenario.New(buildExecutor(nil)).Run(context.Background(), sc, env)
			if note := reporting.SpecLine(result); !strings.HasPrefix(note, "Spec: none used; responses were checked") {
				t.Errorf("%s: %q", file, note)
			}
			// the secret password must not be part of a name, or masking mangles the messages
			if text := reporting.Text(result); strings.Contains(text, "***Token") || strings.Contains(text, "[redacted]Token") ||
				release == "after" && strings.HasSuffix(filepath.ToSlash(file), "2-sign-in.yaml") && !strings.Contains(text, "shopToken") {
				t.Errorf("%s: a masked variable name:\n%s", release, text)
			}
			for _, step := range result.Steps {
				if !step.Passed {
					failed = append(failed, step.Label)
				}
				if step.Label == "Read the account" && release == "after" && step.Response != nil {
					t.Error("the step without a token was sent")
				}
			}
		}
		slices.Sort(failed)
		return failed
	}

	if failed := run("before"); len(failed) != 0 {
		t.Errorf("before: %v", failed)
	}
	want := []string{`A missing customer has an "error" field`, "Creating an order answers 201", "Read a customer", "Read an order", "Read the account"}
	// signing in still answers 200, but the value it should give is not there
	got := run("after")
	got = slices.DeleteFunc(got, func(l string) bool { return l == "Sign in" })
	if !slices.Equal(got, want) {
		t.Errorf("after: %v, want %v", got, want)
	}

	svc.Stop()
	if _, err := os.Stat(dir); !os.IsNotExist(err) || ws.workspacePath != "" {
		t.Errorf("not cleaned up: %v %q", err, ws.workspacePath)
	}
}

// Only one dev server workspace is open at a time, or stopping them would restore the wrong one.
func TestOnlyOneDevServerWorkspaceAtATime(t *testing.T) {
	ws := &WorkspaceService{ctx: context.Background()}
	contract, conformance, demo := NewContractServerService(ws), NewConformanceServerService(ws), NewDemoService(ws)
	if res := contract.OpenWorkspace(); res.Error != "" {
		t.Fatal(res.Error)
	}
	defer contract.Stop()
	if res := conformance.OpenWorkspace(); res.Error == "" {
		conformance.Stop()
		t.Error("the Conformance Server opened over it")
	}
	if res := demo.StartDemo(); res.Error == "" {
		demo.StopDemo()
		t.Error("the Demo Server opened over it")
	}
	contract.Stop()
	if res := conformance.OpenWorkspace(); res.Error != "" {
		t.Fatal(res.Error)
	}
	defer conformance.Stop()
	if res := contract.OpenWorkspace(); res.Error == "" {
		t.Error("it opened over the Conformance Server")
	}
}

// The products scenario tells the user to add this assertion; it must do what it says.
func TestContractServerCurrencyAssertionCatchesTheUnnoticedChange(t *testing.T) {
	ws := &WorkspaceService{ctx: context.Background()}
	svc := NewContractServerService(ws)
	res := svc.OpenWorkspace()
	if res.Error != "" {
		t.Fatal(res.Error)
	}
	defer svc.Stop()
	file := filepath.Join(res.WorkspacePath, "scenarios", "3-what-gets-through", "1-harmless-and-unnoticed.yaml")
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "$[0].currency") {
		t.Fatalf("the description does not give the path:\n%s", data)
	}
	sc, err := serialization.ParseScenarioFile(data, file)
	if err != nil {
		t.Fatal(err)
	}
	sc.Steps[0].Assertions = append(sc.Steps[0].Assertions, domain.Assertion{Type: domain.AssertionJSONPath, Path: "$[0].currency", Operator: "eq", Expected: "EUR"})
	for release, want := range map[string]bool{"before": true, "after": false} {
		env, err := ws.loadEnvFile(filepath.Join(res.WorkspacePath, "environments", release+".yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if got := scenario.New(buildExecutor(nil)).Run(context.Background(), sc, env).Passed; got != want {
			t.Errorf("%s: passed %v", release, got)
		}
	}
}

// A file that is embedded here and not committed is missing from every release, and the tests on the
// machine that has it still pass.
func TestEmbeddedSampleWorkspacesAreInGit(t *testing.T) {
	for _, root := range []string{"demo_workspace", "contract_workspace"} {
		out, err := exec.Command("git", "ls-files", "--", root).Output()
		if err != nil {
			t.Skip("git is not available")
		}
		tracked := strings.Fields(string(out))
		err = filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
			if err == nil && !e.IsDir() && !slices.Contains(tracked, filepath.ToSlash(path)) {
				t.Errorf("%s is not committed (is it ignored?)", filepath.ToSlash(path))
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
