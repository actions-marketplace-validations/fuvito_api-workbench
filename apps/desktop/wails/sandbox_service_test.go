package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The test binary stands in for clrsig when SANDBOX_FAKE is set: it says what it was given, writes a
// file where it runs, and ends as told.
func init() {
	mode := os.Getenv("SANDBOX_FAKE")
	if mode == "" {
		return
	}
	wd, _ := os.Getwd()
	home, _ := os.UserHomeDir()
	for _, a := range os.Args[1:] {
		fmt.Printf("args=[%s]\n", a)
	}
	fmt.Printf("cwd=%s\nhome=%s\nadmin=%q\nseed=%q\nkeep=%q\n", wd, home,
		os.Getenv("ADMIN_TOKEN"), os.Getenv("CLRSIG_SEED"), os.Getenv("SANDBOX_KEEP"))
	if mode == "streams" {
		// the error stream speaks first, as clrsig's notes do
		fmt.Fprintln(os.Stderr, "from-stderr")
		time.Sleep(100 * time.Millisecond)
		fmt.Println("from-stdout")
		os.Exit(0)
	}
	_ = os.WriteFile("written-by-run.txt", []byte("x"), 0o644)
	_ = os.WriteFile(filepath.Join(home, "history"), []byte("x"), 0o644)
	if mode == "slow" {
		time.Sleep(30 * time.Second)
	}
	if mode == "exit1" {
		os.Exit(1)
	}
	os.Exit(0)
}

const sandboxTestExpectations = `
format: 1
family: ok
spec: specs/ok.yaml
prefix: /ok
runs:
  - name: plain
    note: A note.
    check: CS-RUN-001
    args: ['conform', '{spec}', '-b', '{fbase}', '--env', '{root}/clrsig/env.yaml', '--paths', '/a/{{id}}', 'x; echo shell']
    exit: 0
    output: 'args='
    not_output: 'nowhere-in-output'
  - name: more-conditions
    args: ['run', 'a.yaml']
    exit: 0
    passed: true
  - name: judged-by-operation
    args: ['conform', '{spec}']
    exit: 1
    op: /a
  - name: needs-generator
    args: ['diff', '{bigspec}', '{bigspec}']
    exit: 0
  - name: remote
    args: ['conform', 'https://example.com/openapi.yaml']
    exit: 0
`

func sandboxFolder(t *testing.T, expectations string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "expectations", "ok.yaml"), expectations)
	writeFile(t, filepath.Join(dir, "clrsig", "env.yaml"), "schemaVersion: \"1\"\n")
	writeFile(t, filepath.Join(dir, ".venv", "big"), "x")
	return dir
}

func devSandbox(t *testing.T, folder string) *SandboxService {
	t.Helper()
	isolateHome(t)
	s := NewSandboxService()
	s.buildType = func() string { return "dev" }
	s.findCLI = func(context.Context, string) (string, error) { return os.Args[0], nil }
	if folder != "" {
		if err := saveSandboxFolder(folder); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func example(t *testing.T, s *SandboxService, id string) SandboxExample {
	t.Helper()
	info := s.GetSandbox()
	for _, e := range info.Examples {
		if e.ID == id {
			return e
		}
	}
	t.Fatalf("no example %s: %+v", id, info)
	return SandboxExample{}
}

func TestSandbox_RefusesEverythingOutsideADevelopmentRun(t *testing.T) {
	folder := sandboxFolder(t, sandboxTestExpectations)
	for _, build := range []string{"production", "debug", ""} {
		s := devSandbox(t, folder)
		s.buildType = func() string { return build }
		s.findCLI = func(context.Context, string) (string, error) {
			t.Fatalf("%q looked for clrsig", build)
			return "", nil
		}
		s.pickDir = func() (string, error) { t.Fatalf("%q opened a dialog", build); return "", nil }
		if s.Available() {
			t.Errorf("%q: available", build)
		}
		info := s.GetSandbox()
		if info.Folder != "" || len(info.Examples) != 0 || info.Error == "" {
			t.Errorf("%q: %+v", build, info)
		}
		s.ChooseFolder()
		if s.CheckServer().Running || s.GetCLI(cliFromRepository).Error == "" || s.CommandHelp(cliFromRepository, "run") != "" {
			t.Errorf("%q answered", build)
		}
		if run := s.Run("ok/plain", cliFromRepository); run.Error == "" || run.Output != "" {
			t.Errorf("%q ran: %+v", build, run)
		}
	}
}

func TestSandbox_ListsTheExamplesAsTheyAreTyped(t *testing.T) {
	s := devSandbox(t, sandboxFolder(t, sandboxTestExpectations))
	e := example(t, s, "ok/plain")
	want := "clrsig conform specs/ok.yaml -b http://127.0.0.1:8080/ok --env clrsig/env.yaml --paths '/a/{id}' 'x; echo shell'"
	if e.Command != want || e.Group != "conform" || e.Note != "A note." || e.Reference != "CS-RUN-001" || e.Unavailable != "" {
		t.Errorf("%+v", e)
	}
	if got := example(t, s, "ok/more-conditions").NotChecked; len(got) != 1 || got[0] != "passed" {
		t.Errorf("not checked: %v", got)
	}
	if got := example(t, s, "ok/needs-generator").Unavailable; !strings.Contains(got, "500-operation") {
		t.Errorf("bigspec: %q", got)
	}
	if got := example(t, s, "ok/remote").Unavailable; !strings.Contains(got, "example.com") {
		t.Errorf("remote: %q", got)
	}
}

func TestSandbox_RunsInACopyWithItsOwnHomeAndNoShell(t *testing.T) {
	folder := sandboxFolder(t, sandboxTestExpectations)
	s := devSandbox(t, folder)
	realHome, _ := os.UserHomeDir()
	t.Setenv("SANDBOX_FAKE", "exit0")
	t.Setenv("SANDBOX_KEEP", "kept")
	t.Setenv("ADMIN_TOKEN", "do-not-pass")
	t.Setenv("CLRSIG_SEED", "7")

	res := s.Run("ok/plain", cliFromRepository)
	if res.Error != "" || res.Exit != 0 || res.Verdict != verdictExpected {
		t.Fatalf("%+v", res)
	}
	for _, want := range []string{"args=[x; echo shell]", "args=[/a/{id}]", "args=[clrsig/env.yaml]", "cwd=.\n", `admin=""`, `seed=""`, `keep="kept"`} {
		if !strings.Contains(res.Output, want) {
			t.Errorf("output lacks %s:\n%s", want, res.Output)
		}
	}
	if strings.Contains(res.Output, "home="+realHome+"\n") {
		t.Errorf("ran with the real home:\n%s", res.Output)
	}
	if strings.Contains(res.Output, "sandbox"+string(filepath.Separator)+"specs") {
		t.Errorf("the temporary folder shows:\n%s", res.Output)
	}
	if _, err := os.Stat(filepath.Join(folder, "written-by-run.txt")); !os.IsNotExist(err) {
		t.Error("the run wrote into the sandbox itself")
	}
	if _, err := os.Stat(filepath.Join(realHome, "history")); !os.IsNotExist(err) {
		t.Error("the run wrote into the real home")
	}
}

func TestCopySandbox_TakesGitOnlyWhenAsked(t *testing.T) {
	folder := sandboxFolder(t, sandboxTestExpectations)
	writeFile(t, filepath.Join(folder, ".git", "HEAD"), "ref")
	for _, withGit := range []bool{false, true} {
		to := filepath.Join(t.TempDir(), "copy")
		if err := copySandbox(folder, to, withGit); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(to, ".git", "HEAD")); (err == nil) != withGit {
			t.Errorf("withGit=%v: %v", withGit, err)
		}
		if _, err := os.Stat(filepath.Join(to, ".venv")); !os.IsNotExist(err) {
			t.Error("the virtual environment was copied")
		}
		if _, err := os.Stat(filepath.Join(to, "clrsig", "env.yaml")); err != nil {
			t.Error(err)
		}
	}
}

func TestSandbox_AnExpectedFailureIsNotMistaken(t *testing.T) {
	s := devSandbox(t, sandboxFolder(t, sandboxTestExpectations))
	t.Setenv("SANDBOX_FAKE", "exit1")
	res := s.Run("ok/plain", cliFromRepository)
	if res.Exit != 1 || res.Verdict != verdictUnexpected || len(res.Reasons) == 0 {
		t.Errorf("exit 1 where 0 is expected: %+v", res)
	}
	if res := s.Run("ok/judged-by-operation", cliFromRepository); res.Verdict != verdictPartly || !strings.Contains(res.Reasons[0], "exit code is not compared") {
		t.Errorf("judged by operation: %+v", res)
	}
}

// The sandbox's patterns are written against standard output followed by standard error.
func TestSandbox_ComparesAsTheScriptDoesAndShowsAsPrinted(t *testing.T) {
	s := devSandbox(t, sandboxFolder(t, `
family: ok
runs:
  - name: both
    args: [run]
    exit: 0
    output: 'from-stdout[\s\S]*from-stderr'
`))
	t.Setenv("SANDBOX_FAKE", "streams")
	res := s.Run("ok/both", cliFromRepository)
	if res.Verdict != verdictExpected {
		t.Errorf("%+v", res)
	}
	if first, second := strings.Index(res.Output, "from-stderr"), strings.Index(res.Output, "from-stdout"); first < 0 || second < first {
		t.Errorf("not shown as printed: %q", res.Output)
	}
}

func TestJudgeSandbox(t *testing.T) {
	cases := []struct {
		name    string
		example SandboxExample
		exit    int
		output  string
		want    string
	}{
		{"match", SandboxExample{Exit: 1, Contains: `1\s+failed`}, 1, "1 failed", verdictExpected},
		{"text missing", SandboxExample{Contains: "PASSED"}, 0, "FAILED", verdictUnexpected},
		{"forbidden text", SandboxExample{NotContains: "secret"}, 0, "a secret", verdictUnexpected},
		{"too slow", SandboxExample{MaxSeconds: 1}, 0, "", verdictUnexpected},
		{"unreadable pattern is never a pass", SandboxExample{Contains: `(?!x)`}, 0, "x", verdictUnchecked},
		{"conditions left to the script", SandboxExample{NotChecked: []string{"finding"}}, 0, "", verdictPartly},
		{"wrong exit wins over partly", SandboxExample{NotChecked: []string{"finding"}}, 2, "", verdictUnexpected},
	}
	for _, c := range cases {
		if got, _ := judgeSandbox(c.example, c.exit, c.output, 2*time.Second); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

func TestSandbox_StopEndsTheRunAndOnlyOneRunsAtATime(t *testing.T) {
	s := devSandbox(t, sandboxFolder(t, sandboxTestExpectations))
	t.Setenv("SANDBOX_FAKE", "slow")
	done := make(chan SandboxRun)
	go func() { done <- s.Run("ok/plain", cliFromRepository) }()
	deadline := time.Now().Add(10 * time.Second)
	for {
		s.mu.Lock()
		running := s.cancel != nil
		s.mu.Unlock()
		if running {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the run did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if second := s.Run("ok/plain", cliFromRepository); !strings.Contains(second.Error, "another example is running") {
		t.Errorf("second: %+v", second)
	}
	s.Stop()
	select {
	case res := <-done:
		if !res.Stopped || res.Verdict != verdictUnchecked {
			t.Errorf("%+v", res)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("Stop did not end the run")
	}
}

func TestSandbox_SaysWhatIsWrongWithAFolder(t *testing.T) {
	s := devSandbox(t, "")
	if info := s.GetSandbox(); info.Folder != "" || info.Error != "" {
		t.Errorf("nothing chosen is not an error: %+v", info)
	}
	empty := t.TempDir()
	s.pickDir = func() (string, error) { return empty, nil }
	if info := s.ChooseFolder(); !strings.Contains(info.Error, "expectations") || info.Folder != "" || loadSandboxFolder() != "" {
		t.Errorf("a wrong folder: %+v", info)
	}
	good := sandboxFolder(t, sandboxTestExpectations)
	s.pickDir = func() (string, error) { return good, nil }
	if info := s.ChooseFolder(); info.Error != "" || info.Folder != good || len(info.Examples) != 5 {
		t.Errorf("a good folder: %+v", info)
	}
	writeFile(t, filepath.Join(good, "expectations", "bad.yaml"), "family: x\nruns:\n  - name: no-exit\n    args: [run]\n")
	if info := s.GetSandbox(); !strings.Contains(info.Error, "no-exit") {
		t.Errorf("an incomplete entry: %+v", info)
	}
}

func TestSandbox_CheckServerAsksOnceAndFollowsNoRedirect(t *testing.T) {
	s := devSandbox(t, "")
	var paths []string
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if status == http.StatusFound {
			w.Header().Set("Location", "/elsewhere")
		}
		w.WriteHeader(status)
	}))
	s.baseURL = srv.URL
	if got := s.CheckServer(); !got.Running || len(paths) != 1 || paths[0] != "/ok/health" {
		t.Errorf("%+v %v", got, paths)
	}
	status, paths = http.StatusFound, nil
	if got := s.CheckServer(); got.Running || len(paths) != 1 {
		t.Errorf("redirect: %+v %v", got, paths)
	}
	srv.Close()
	if got := s.CheckServer(); got.Running || !strings.Contains(got.Detail, "nothing answered") {
		t.Errorf("closed: %+v", got)
	}
}

func TestWithoutFolder(t *testing.T) {
	root := filepath.Join(t.TempDir(), "sandbox")
	sep := string(filepath.Separator)
	text := root + sep + "a.yaml " + root + "/b/c.yaml " + filepath.ToSlash(root) + "/d.yaml " + root +
		" " + strings.ReplaceAll(root+sep+"e.json", `\`, `\\`)
	if got, want := withoutFolder(text, root), "a.yaml b/c.yaml d.yaml . e.json"; got != want {
		t.Errorf("%q", got)
	}
}

func TestCappedBuffer(t *testing.T) {
	b := &cappedBuffer{limit: 4}
	if n, err := b.Write([]byte("abcdefg")); n != 7 || err != nil || b.String() != "abcd" {
		t.Errorf("%d %v %q", n, err, b.String())
	}
	if _, err := b.ReadFrom(strings.NewReader("more")); err != nil || b.String() != "abcd" {
		t.Errorf("ReadFrom went around the limit: %v %q", err, b.String())
	}
}
