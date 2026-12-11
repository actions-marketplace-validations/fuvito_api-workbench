package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const lintSpecClean = `openapi: "3.0.3"
info: {title: clean, version: "1"}
paths:
  /a:
    get:
      operationId: a
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema: {type: object, required: [id], properties: {id: {type: integer}}}
`

const lintSpecNoID = `openapi: "3.0.3"
info: {title: noid, version: "1"}
paths:
  /a:
    get:
      responses: {"200": {description: ok}}
`

const lintSpecBroken = `openapi: "3.0.3"
info: {title: broken, version: "1"}
paths:
  /a:
    get:
      operationId: a
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema: {type: object, required: [id, email], properties: {id: {type: integer}}}
`

func TestValidateSpec_ReportsProblemsInTheDocument(t *testing.T) {
	project(t, map[string]string{"clean.yaml": lintSpecClean, "noid.yaml": lintSpecNoID, "broken.yaml": lintSpecBroken, "s.yaml": goodScenario})

	if out, err := exec(t, "validate", "--spec", "clean.yaml"); err != nil || !strings.Contains(out, "clean.yaml  OK") {
		t.Fatalf("a clean spec passes, with no scenario given: %v\n%s", err, out)
	}

	out, err := exec(t, "validate", "--spec", "broken.yaml")
	if exitCodeOf(err) != 1 || !strings.Contains(out, "[CS-SPEC-002]") || !strings.Contains(out, `"email"`) || !strings.Contains(out, "Fix:") {
		t.Fatalf("an undeclared required property is an error with its check, why and fix: %v\n%s", err, out)
	}

	out, err = exec(t, "validate", "--spec", "noid.yaml")
	if err != nil || !strings.Contains(out, "note: [CS-SPEC-001]") {
		t.Fatalf("a missing operationId is a note and does not fail: %v\n%s", err, out)
	}
	if out, err := exec(t, "validate", "--spec", "noid.yaml", "--strict"); exitCodeOf(err) != 1 || !strings.Contains(out, "warning: [CS-SPEC-001]") {
		t.Fatalf("--strict makes it a failing warning: %v\n%s", err, out)
	}
}

func TestValidateSpec_WorksWithScenariosJSONAndAProjectFile(t *testing.T) {
	project(t, map[string]string{
		"noid.yaml":   lintSpecNoID,
		"s.yaml":      goodScenario,
		"clrsig.yaml": "schemaVersion: \"1\"\n",
	})
	out, err := exec(t, "validate", "--spec", "noid.yaml", "s.yaml", "--format", "json")
	if err != nil || !strings.Contains(out, `"notes"`) || !strings.Contains(out, "CS-SPEC-001") || !strings.Contains(out, `"valid": true`) {
		t.Fatalf("%v\n%s", err, out)
	}
	if _, err := exec(t, "validate", "--spec", "missing.yaml"); exitCodeOf(err) != 1 {
		t.Errorf("a spec that cannot be read fails: %v", err)
	}
	if _, err := exec(t, "validate"); err == nil || !strings.Contains(err.Error(), "--spec") {
		t.Errorf("with nothing to check the error mentions --spec: %v", err)
	}
}

// A refused spec lists every fault in one run, keeps exit code 1, and is complete in JSON.
func TestValidateSpecListsEveryFaultOfARefusedSpec(t *testing.T) {
	dir := t.TempDir()
	spec := filepath.Join(dir, "faulty.yaml")
	text := "openapi: 3.0.3\ninfo: {title: t, version: '1'}\npaths:\n  /a/{id}:\n    get:\n      operationId: x\n      responses: {'200': {description: ok}}\n  /b:\n    get:\n      operationId: x\n      responses: {'200': {}}\ncomponents:\n  schemas:\n"
	for i := 0; i < 25; i++ {
		text += fmt.Sprintf("    S%02d: {type: string, default: 4}\n", i)
	}
	if err := os.WriteFile(spec, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec(t, "validate", "--spec", spec)
	if exitCodeOf(err) != 1 {
		t.Fatalf("exit %d: %v\n%s", exitCodeOf(err), err, out)
	}
	for _, want := range []string{"PARSE ERROR: parsing spec: invalid OpenAPI spec", "does not load: 3 errors", "path parameters", "description of the response", "same operation id", "(line 5)", "[CS-SPEC-003]", "... and 5 more of CS-SPEC-003"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
	out, err = exec(t, "validate", "--spec", spec, "--format", "json")
	if exitCodeOf(err) != 1 {
		t.Fatalf("exit %d: %v", exitCodeOf(err), err)
	}
	var report []struct {
		Loads             *bool                    `json:"loads"`
		SpecReportVersion string                   `json:"specReportVersion"`
		Error             string                   `json:"error"`
		Issues            []struct{ Check string } `json:"issues"`
		Notes             []struct {
			Check string
			Line  int
		} `json:"notes"`
	}
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	r := report[0]
	if r.Loads == nil || *r.Loads || r.SpecReportVersion != "1" || r.Error == "" || len(r.Issues) != 3 || len(r.Notes) < 25 || r.Notes[0].Line == 0 {
		t.Errorf("%+v", r)
	}
}

// Scripts match "OK" followed by the first note, so the count of a spec that loads comes after.
func TestValidateSpecKeepsOKBeforeTheFirstNote(t *testing.T) {
	spec := filepath.Join(t.TempDir(), "noid.yaml")
	if err := os.WriteFile(spec, []byte("openapi: 3.0.3\ninfo: {title: t, version: '1'}\npaths:\n  /a:\n    get:\n      responses: {'200': {description: ok}}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec(t, "validate", "--spec", spec)
	if err != nil || !regexp.MustCompile(`OK\s+note: \[CS-SPEC-001\][^\n]*\n  possible: \[CS-SPEC-008\][^\n]*\n  loads: 0 errors, 1 warning, 1 possible problem \(may or may not be errors\)\n`).MatchString(out) {
		t.Fatalf("%v\n%q", err, out)
	}
}

func TestValidateSpecWritesAPage(t *testing.T) {
	dir := t.TempDir()
	spec := filepath.Join(dir, "refused.yaml")
	if err := os.WriteFile(spec, []byte("openapi: 3.0.3\ninfo: {title: t, version: '1'}\npaths:\n  /a:\n    get:\n      responses: {'200': {}}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	page := filepath.Join(dir, "out", "spec.html")
	if out, err := exec(t, "validate", "--spec", spec, "--format", "html", "--output", page); exitCodeOf(err) != 1 {
		t.Fatalf("a refused spec exits 1: %v\n%s", err, out)
	}
	if data, err := os.ReadFile(page); err != nil || !strings.Contains(string(data), "DOES NOT LOAD") {
		t.Fatalf("%v\n%s", err, data)
	}
	fine := filepath.Join(dir, "fine.yaml")
	if err := os.WriteFile(fine, []byte("openapi: 3.0.3\ninfo: {title: t, version: '1'}\npaths:\n  /a:\n    get:\n      responses: {'200': {description: ok}}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec(t, "validate", "--spec", fine, "--format", "markdown"); err != nil || !strings.Contains(out, "**LOADS**") {
		t.Fatalf("%v\n%s", err, out)
	}
	if _, err := exec(t, "validate", "--spec", fine, "--format", "markdown", "--strict"); exitCodeOf(err) != 1 {
		t.Errorf("with --strict its warning fails: %v", err)
	}
	for _, args := range [][]string{{"validate", "--format", "html", fine}, {"validate", "--spec", fine, "--format", "html", fine}} {
		if _, err := exec(t, args...); err == nil || !strings.Contains(err.Error(), "no scenario files") {
			t.Errorf("%v: %v", args, err)
		}
	}
}

// A possible problem may be intended: it fails nothing, also with --strict.
func TestPossibleProblemsNeverFailValidate(t *testing.T) {
	spec := filepath.Join(t.TempDir(), "possible.yaml")
	if err := os.WriteFile(spec, []byte("openapi: 3.0.3\ninfo: {title: t, version: '1'}\npaths:\n  /a:\n    get:\n      operationId: a\n      responses: {'200': {description: ok}}\ncomponents:\n  schemas:\n    Left: {type: string}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec(t, "validate", "--spec", spec, "--strict")
	if err != nil || !strings.Contains(out, "OK") || !strings.Contains(out, "possible: [CS-SPEC-007]") || !strings.Contains(out, "2 possible problems") {
		t.Fatalf("%v\n%s", err, out)
	}
	out, err = exec(t, "validate", "--spec", spec, "--strict", "--format", "json")
	var report []struct {
		Valid    bool
		Warnings []any
		Possible []struct{ Check string }
	}
	if err != nil || json.Unmarshal([]byte(out), &report) != nil || !report[0].Valid || len(report[0].Warnings) != 0 || len(report[0].Possible) != 2 {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := exec(t, "validate", "--spec", spec, "--strict", "--format", "markdown"); err != nil || !strings.Contains(out, "may or may not be errors") {
		t.Errorf("%v\n%s", err, out)
	}
}
