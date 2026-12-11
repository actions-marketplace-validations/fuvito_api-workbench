package main

// The API Sandbox page of development runs: it lists the command examples that the separate
// api-workbench-sandbox project keeps in expectations/, and runs the real clrsig for one of them.
// Design: docs/enhancements/2026-12-01-local-test-projects.md.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"gopkg.in/yaml.v3"
)

const (
	sandboxBaseURL    = "http://127.0.0.1:8080"
	sandboxRepo       = "https://github.com/fuvito/api-workbench-sandbox"
	sandboxRunLimit   = 3 * time.Minute
	sandboxBuildLimit = 5 * time.Minute
	sandboxShownBytes = 200 << 10
	sandboxKeptBytes  = 32 << 20

	cliFromRepository = "repository"
	cliInstalled      = "installed"
)

// Verdicts say whether an example behaved as the sandbox expects, which is not whether clrsig passed:
// many examples expect a failure.
const (
	verdictExpected   = "expected"
	verdictUnexpected = "unexpected"
	verdictPartly     = "partly"
	verdictUnchecked  = "unchecked"
)

var errNotDev = errors.New("only available in a development run of the app (wails dev)")

// SandboxExample is one command example of the sandbox, ready to show.
type SandboxExample struct {
	ID          string   `json:"id"`
	Group       string   `json:"group"` // the clrsig command: conform, run, ...
	Family      string   `json:"family"`
	Note        string   `json:"note"`
	Reference   string   `json:"reference"`
	Command     string   `json:"command"` // as typed in the sandbox folder
	Exit        int      `json:"exit"`
	Contains    string   `json:"contains"`
	NotContains string   `json:"notContains"`
	MaxSeconds  float64  `json:"maxSeconds"`
	NotChecked  []string `json:"notChecked"`  // conditions only the sandbox's own script checks
	Unavailable string   `json:"unavailable"` // why it cannot be run from the app

	args         []string
	unset        []string
	family       sandboxFamily
	exitByOpOnly bool
}

type SandboxInfo struct {
	BaseURL  string           `json:"baseUrl"`
	Repo     string           `json:"repo"`
	Folder   string           `json:"folder"`
	Examples []SandboxExample `json:"examples"`
	Error    string           `json:"error,omitempty"`
}

type SandboxServer struct {
	Running bool   `json:"running"`
	Detail  string `json:"detail"`
}

type SandboxCLI struct {
	Version string `json:"version"`
	Path    string `json:"path"`
	Error   string `json:"error,omitempty"`
}

type SandboxRun struct {
	Exit       int      `json:"exit"`
	Output     string   `json:"output"`
	DurationMs int64    `json:"durationMs"`
	Verdict    string   `json:"verdict"`
	Reasons    []string `json:"reasons"`
	Stopped    bool     `json:"stopped"`
	Cut        bool     `json:"cut"`
	Error      string   `json:"error,omitempty"` // the command did not run to an end
}

type SandboxService struct {
	ctx       context.Context
	buildType func() string
	pickDir   func() (string, error)
	baseURL   string
	findCLI   func(ctx context.Context, source string) (string, error)

	mu     sync.Mutex
	cancel context.CancelFunc // the run in progress

	buildMu  sync.Mutex
	buildDir string
	built    string
}

func NewSandboxService() *SandboxService {
	s := &SandboxService{baseURL: sandboxBaseURL}
	s.buildType = func() string {
		if s.ctx == nil {
			return ""
		}
		return runtime.Environment(s.ctx).BuildType
	}
	s.pickDir = func() (string, error) {
		return runtime.OpenDirectoryDialog(s.ctx, runtime.OpenDialogOptions{Title: "Choose the api-workbench-sandbox folder"})
	}
	s.findCLI = s.locateCLI
	return s
}

func (s *SandboxService) setContext(ctx context.Context) { s.ctx = ctx }

// Available is true only under "wails dev". Every other method checks it too, so hiding the menu is
// not the only guard.
func (s *SandboxService) Available() bool { return s.buildType() == "dev" }

func (s *SandboxService) shutdown() {
	s.Stop()
	s.buildMu.Lock()
	defer s.buildMu.Unlock()
	if s.buildDir != "" {
		_ = os.RemoveAll(s.buildDir)
		s.buildDir, s.built = "", ""
	}
}

// GetSandbox reads the examples from the chosen folder.
func (s *SandboxService) GetSandbox() SandboxInfo {
	info := SandboxInfo{BaseURL: s.baseURL, Repo: sandboxRepo, Examples: []SandboxExample{}}
	if !s.Available() {
		info.Error = errNotDev.Error()
		return info
	}
	info.Folder = loadSandboxFolder()
	if info.Folder == "" {
		return info
	}
	examples, err := readSandboxExamples(info.Folder, s.baseURL)
	if err != nil {
		info.Error = err.Error()
		return info
	}
	info.Examples = examples
	return info
}

// ChooseFolder asks for the sandbox folder and remembers it. A folder without examples is not kept.
func (s *SandboxService) ChooseFolder() SandboxInfo {
	if !s.Available() {
		return s.GetSandbox()
	}
	dir, err := s.pickDir()
	if err != nil || dir == "" {
		return s.GetSandbox()
	}
	if _, err := readSandboxExamples(dir, s.baseURL); err != nil {
		info := s.GetSandbox()
		info.Error = err.Error()
		return info
	}
	if err := saveSandboxFolder(dir); err != nil {
		info := s.GetSandbox()
		info.Error = "the folder could not be remembered: " + err.Error()
		return info
	}
	return s.GetSandbox()
}

// CheckServer sends one request to the sandbox's health address on this computer.
func (s *SandboxService) CheckServer() SandboxServer {
	if !s.Available() {
		return SandboxServer{Detail: errNotDev.Error()}
	}
	client := &http.Client{
		Timeout:       3 * time.Second,
		Transport:     &http.Transport{Proxy: nil},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	address := s.baseURL + "/ok/health"
	res, err := client.Get(address)
	if err != nil {
		return SandboxServer{Detail: "nothing answered at " + address}
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return SandboxServer{Detail: fmt.Sprintf("%s answered %d, so this may be another program", address, res.StatusCode)}
	}
	return SandboxServer{Running: true, Detail: address + " answered 200"}
}

// GetCLI prepares the chosen clrsig and says which one it is.
func (s *SandboxService) GetCLI(source string) SandboxCLI {
	if !s.Available() {
		return SandboxCLI{Error: errNotDev.Error()}
	}
	path, err := s.findCLI(s.baseContext(), source)
	if err != nil {
		return SandboxCLI{Error: err.Error()}
	}
	out, err := runPlain(s.baseContext(), path, "--version")
	if err != nil {
		return SandboxCLI{Path: path, Error: "could not read its version: " + err.Error()}
	}
	return SandboxCLI{Path: path, Version: strings.TrimSpace(out)}
}

var sandboxCommandName = regexp.MustCompile(`^[a-z]+$`)

// CommandHelp is clrsig's own help for one command, so the explanation always fits the program that runs.
func (s *SandboxService) CommandHelp(source, command string) string {
	if !s.Available() || !sandboxCommandName.MatchString(command) {
		return ""
	}
	path, err := s.findCLI(s.baseContext(), source)
	if err != nil {
		return err.Error()
	}
	out, err := runPlain(s.baseContext(), path, command, "--help")
	if err != nil {
		return "could not read the help: " + err.Error()
	}
	return out
}

// Run runs one listed example in a temporary copy of the sandbox, with its own home folder.
func (s *SandboxService) Run(id, source string) SandboxRun {
	failed := func(msg string) SandboxRun {
		return SandboxRun{Verdict: verdictUnchecked, Reasons: []string{}, Error: msg}
	}
	if !s.Available() {
		return failed(errNotDev.Error())
	}
	folder := loadSandboxFolder()
	examples, err := readSandboxExamples(folder, s.baseURL)
	if err != nil {
		return failed(err.Error())
	}
	i := slices.IndexFunc(examples, func(e SandboxExample) bool { return e.ID == id })
	if i < 0 {
		return failed("this example is no longer in the sandbox: reload the list")
	}
	example := examples[i]
	if example.Unavailable != "" {
		return failed(example.Unavailable)
	}

	ctx, cancel := context.WithTimeout(s.baseContext(), sandboxRunLimit)
	s.mu.Lock()
	if s.cancel != nil {
		s.mu.Unlock()
		cancel()
		return failed("another example is running: stop it or wait")
	}
	s.cancel = cancel
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.cancel = nil
		s.mu.Unlock()
		cancel()
	}()

	cli, err := s.findCLI(ctx, source)
	if err != nil {
		return failed(err.Error())
	}
	work, err := os.MkdirTemp("", "clrsig-sandbox-run-*")
	if err != nil {
		return failed("could not make a temporary folder: " + err.Error())
	}
	defer os.RemoveAll(work)
	root, home := filepath.Join(work, "sandbox"), filepath.Join(work, "home")
	// Git's own files are most of the folder, and only comparing with a revision reads them
	needsGit := slices.Contains(example.args, "--changed-against")
	if err := copySandbox(folder, root, needsGit); err != nil {
		return failed("could not copy the sandbox: " + err.Error())
	}
	if err := os.MkdirAll(home, 0o755); err != nil {
		return failed(err.Error())
	}

	args := make([]string, len(example.args))
	family := example.family
	for n, a := range example.args {
		args[n] = fillSandboxArg(a, filepath.Join(root, filepath.FromSlash(family.spec)), s.baseURL, s.baseURL+family.prefix, root)
	}

	// The page shows both streams as printed. The comparison reads all of standard output and then
	// all of standard error, as the sandbox's script does, or a pattern over both would not match.
	var printed sync.Mutex
	out := &cappedBuffer{limit: sandboxKeptBytes}
	stdout, stderr := &cappedBuffer{limit: sandboxKeptBytes}, &cappedBuffer{limit: sandboxKeptBytes}
	both := &lockedWriter{mu: &printed, w: out}
	cmd := exec.CommandContext(ctx, cli, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = root, io.MultiWriter(stdout, both), io.MultiWriter(stderr, both)
	cmd.Env = sandboxEnv(os.Environ(), home, example.unset)
	cmd.WaitDelay = 5 * time.Second
	hideConsole(cmd)
	started := time.Now()
	err = cmd.Run()
	elapsed := time.Since(started)

	res := SandboxRun{DurationMs: elapsed.Milliseconds(), Reasons: []string{}, Verdict: verdictUnchecked}
	full := out.String()
	// the temporary folder means nothing to a reader
	shown := withoutFolder(full, root)
	if len(shown) > sandboxShownBytes {
		shown, res.Cut = strings.ToValidUTF8(shown[:sandboxShownBytes], ""), true
	}
	res.Output = shown
	var exit *exec.ExitError
	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		res.Stopped, res.Error = true, "stopped before it ended"
		return res
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		res.Error = fmt.Sprintf("no end after %s, so it was stopped", sandboxRunLimit)
		return res
	case err != nil && !errors.As(err, &exit):
		res.Error = "clrsig could not be run: " + err.Error()
		return res
	}
	res.Exit = cmd.ProcessState.ExitCode()
	res.Verdict, res.Reasons = judgeSandbox(example, res.Exit, stdout.String()+"\n"+stderr.String(), elapsed)
	return res
}

// withoutFolder writes paths inside the temporary copy as paths in the sandbox folder. On Windows a
// path may mix both separators, and a JSON report doubles the backslashes.
func withoutFolder(text, root string) string {
	// A program reports its working folder by its real path, which differs under a linked folder
	// (macOS /var). It goes first: it contains the linked form.
	if real, err := filepath.EvalSymlinks(root); err == nil && real != root {
		text = withoutForms(text, real)
	}
	return withoutForms(text, root)
}

func withoutForms(text, root string) string {
	forms := []string{root, filepath.ToSlash(root), strings.ReplaceAll(root, `\`, `\\`)}
	for _, form := range forms {
		for _, separator := range []string{`\\`, `\`, "/"} {
			text = strings.ReplaceAll(text, form+separator, "")
		}
	}
	for _, form := range forms {
		text = strings.ReplaceAll(text, form, ".")
	}
	return text
}

// Stop ends the run in progress, if any.
func (s *SandboxService) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *SandboxService) baseContext() context.Context {
	if s.ctx != nil {
		return s.ctx
	}
	return context.Background()
}

// locateCLI builds clrsig from this repository once per app run, or finds the installed one.
func (s *SandboxService) locateCLI(ctx context.Context, source string) (string, error) {
	switch source {
	case cliInstalled:
		path, err := exec.LookPath("clrsig")
		if err != nil {
			return "", errors.New("no clrsig is installed: it was not found on PATH")
		}
		return path, nil
	case cliFromRepository:
	default:
		return "", fmt.Errorf("unknown clrsig choice %q", source)
	}
	s.buildMu.Lock()
	defer s.buildMu.Unlock()
	if s.built != "" {
		return s.built, nil
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	repo := findRepositoryRoot(wd)
	if repo == "" {
		return "", fmt.Errorf("the api-workbench repository was not found above %s, so clrsig cannot be built from it", wd)
	}
	if s.buildDir == "" {
		if s.buildDir, err = os.MkdirTemp("", "clrsig-sandbox-cli-*"); err != nil {
			return "", err
		}
	}
	target := filepath.Join(s.buildDir, "clrsig"+exeSuffix())
	ctx, cancel := context.WithTimeout(ctx, sandboxBuildLimit)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "build", "-o", target, "./apps/cli")
	cmd.Dir = repo
	hideConsole(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("building clrsig from %s failed: %v\n%s", repo, err, out)
	}
	s.built = target
	return target, nil
}

func findRepositoryRoot(dir string) string {
	for {
		if _, err := os.Stat(filepath.Join(dir, "apps", "cli", "main.go")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func runPlain(ctx context.Context, path string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	hideConsole(cmd)
	out, err := cmd.Output()
	return string(out), err
}

// ---- reading the examples ----

type sandboxFamily struct{ spec, prefix string }

type sandboxFile struct {
	Family string `yaml:"family"`
	Spec   string `yaml:"spec"`
	Prefix string `yaml:"prefix"`
	Runs   []struct {
		Name       string         `yaml:"name"`
		Note       string         `yaml:"note"`
		Reference  string         `yaml:"reference"`
		Args       []any          `yaml:"args"`
		Exit       *int           `yaml:"exit"`
		Output     string         `yaml:"output"`
		NotOutput  string         `yaml:"not_output"`
		MaxSeconds float64        `yaml:"max_seconds"`
		Unset      []string       `yaml:"unset"`
		Check      string         `yaml:"check"`
		LocalOnly  bool           `yaml:"local_only"`
		Rest       map[string]any `yaml:",inline"`
	} `yaml:"runs"`
}

func readSandboxExamples(folder, baseURL string) ([]SandboxExample, error) {
	if folder == "" {
		return nil, errors.New("choose the api-workbench-sandbox folder first")
	}
	files, err := filepath.Glob(filepath.Join(folder, "expectations", "*.yaml"))
	if err != nil || len(files) == 0 {
		return nil, fmt.Errorf("%s holds no expectations/*.yaml files: choose the folder of the api-workbench-sandbox project", folder)
	}
	slices.Sort(files)
	examples := []SandboxExample{}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		var parsed sandboxFile
		if err := yaml.Unmarshal(data, &parsed); err != nil {
			return nil, fmt.Errorf("%s cannot be read: %w", file, err)
		}
		family := sandboxFamily{spec: parsed.Spec, prefix: parsed.Prefix}
		for _, run := range parsed.Runs {
			if run.Name == "" || len(run.Args) == 0 || run.Exit == nil {
				return nil, fmt.Errorf("%s: every entry under runs needs name, args and exit (entry %q)", file, run.Name)
			}
			e := SandboxExample{
				ID: parsed.Family + "/" + run.Name, Family: parsed.Family, Note: strings.TrimSpace(run.Note),
				Reference: run.Reference, Exit: *run.Exit, Contains: run.Output, NotContains: run.NotOutput,
				MaxSeconds: run.MaxSeconds, NotChecked: []string{}, unset: run.Unset, family: family,
			}
			if run.Check != "" {
				e.Reference = run.Check
			}
			for _, a := range run.Args {
				e.args = append(e.args, fmt.Sprint(a))
			}
			e.Group = e.args[0]
			// a key the app does not know may be a condition, so it must not be passed over silently
			for key := range run.Rest {
				e.NotChecked = append(e.NotChecked, key)
			}
			slices.Sort(e.NotChecked)
			_, e.exitByOpOnly = run.Rest["op"]
			e.Command = displaySandboxCommand(e.args, family, baseURL)
			e.Unavailable = whySandboxCannotRun(e.args, baseURL)
			examples = append(examples, e)
		}
	}
	return examples, nil
}

var sandboxPlaceholder = regexp.MustCompile(`\{\{|\}\}|\{(spec|base|fbase|root|bigspec)\}`)

// fillSandboxArg reads an argument as the sandbox's script does (Python str.format): {{ is a brace.
func fillSandboxArg(arg, spec, base, fbase, root string) string {
	return sandboxPlaceholder.ReplaceAllStringFunc(arg, func(m string) string {
		switch m {
		case "{{":
			return "{"
		case "}}":
			return "}"
		case "{spec}":
			return spec
		case "{base}":
			return base
		case "{fbase}":
			return fbase
		case "{root}":
			return root
		}
		return m
	})
}

// displaySandboxCommand is the command as typed in the sandbox folder, in a bash-like quoting.
func displaySandboxCommand(args []string, family sandboxFamily, base string) string {
	parts := []string{"clrsig"}
	for _, a := range args {
		filled := fillSandboxArg(a, family.spec, base, base+family.prefix, ".")
		filled = strings.TrimPrefix(filled, "./")
		if filled == "" || strings.ContainsAny(filled, " \t\"'{}$&|<>*?;()") {
			filled = "'" + strings.ReplaceAll(filled, "'", `'\''`) + "'"
		}
		parts = append(parts, filled)
	}
	return strings.Join(parts, " ")
}

func whySandboxCannotRun(args []string, base string) string {
	for _, a := range args {
		if strings.Contains(a, "{bigspec}") {
			return "it needs a 500-operation document that only the sandbox's own script generates"
		}
		filled := fillSandboxArg(a, "spec", base, base, ".")
		if i := strings.Index(filled, "http"); i >= 0 {
			if u, err := url.Parse(filled[i:]); err == nil && (u.Scheme == "http" || u.Scheme == "https") && !isLoopbackHost(u.Hostname()) {
				return "it names an address that is not on this computer: " + u.Host
			}
		}
	}
	return ""
}

// ---- running ----

// sandboxEnv gives the run its own home folder, so the developer's history, coverage and telemetry
// choice stay untouched, and removes settings that would change what an example does.
func sandboxEnv(environ []string, home string, unset []string) []string {
	out := []string{}
	for _, kv := range environ {
		name, _, _ := strings.Cut(kv, "=")
		upper := strings.ToUpper(name)
		if upper == "HOME" || upper == "USERPROFILE" || upper == "ADMIN_TOKEN" || strings.HasPrefix(upper, "CLRSIG_") ||
			slices.ContainsFunc(unset, func(u string) bool { return strings.EqualFold(u, name) }) {
			continue
		}
		out = append(out, kv)
	}
	return append(out, "HOME="+home, "USERPROFILE="+home)
}

var sandboxNotCopied = []string{".venv", "node_modules", "__pycache__", ".pytest_cache", ".ruff_cache", ".mypy_cache", ".idea", ".clrsig-coverage"}

func copySandbox(from, to string, withGit bool) error {
	return filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, rel)
		if entry.IsDir() {
			if slices.Contains(sandboxNotCopied, entry.Name()) || (entry.Name() == ".git" && !withGit) {
				return filepath.SkipDir
			}
			return os.MkdirAll(target, 0o755)
		}
		// a link could lead a run out of the copy
		if !entry.Type().IsRegular() {
			return nil
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	})
}

// judgeSandbox compares only what is plain to compare: the exit code, the two text patterns and a
// time limit. What the sandbox's script checks beyond that is reported as not checked.
func judgeSandbox(e SandboxExample, exit int, output string, elapsed time.Duration) (string, []string) {
	wrong, unread := []string{}, []string{}
	if !e.exitByOpOnly && exit != e.Exit {
		wrong = append(wrong, fmt.Sprintf("exit code %d, expected %d", exit, e.Exit))
	}
	for _, p := range []struct {
		pattern string
		want    bool
	}{{e.Contains, true}, {e.NotContains, false}} {
		if p.pattern == "" {
			continue
		}
		re, err := regexp.Compile(p.pattern)
		if err != nil {
			unread = append(unread, "the app cannot read this text pattern: "+p.pattern)
			continue
		}
		if re.MatchString(output) != p.want {
			if p.want {
				wrong = append(wrong, "the expected text is not in the output")
			} else {
				wrong = append(wrong, "the output holds text that must not be there")
			}
		}
	}
	if e.MaxSeconds > 0 && elapsed.Seconds() > e.MaxSeconds {
		wrong = append(wrong, fmt.Sprintf("took %.1f s, more than %g s", elapsed.Seconds(), e.MaxSeconds))
	}
	switch {
	case len(wrong) > 0:
		return verdictUnexpected, append(wrong, unread...)
	case len(unread) > 0:
		return verdictUnchecked, unread
	case len(e.NotChecked) > 0:
		reason := "not checked here, only by the sandbox's own script: " + strings.Join(e.NotChecked, ", ")
		if e.exitByOpOnly {
			reason += " (so the exit code is not compared either)"
		}
		return verdictPartly, []string{reason}
	}
	return verdictExpected, []string{}
}

type cappedBuffer struct {
	bytes.Buffer
	limit int
}

// Write keeps the first bytes and accepts the rest, so a large report does not stop the command.
func (b *cappedBuffer) Write(p []byte) (int, error) {
	if room := b.limit - b.Len(); room > 0 {
		b.Buffer.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

// ReadFrom of bytes.Buffer would go around the limit.
func (b *cappedBuffer) ReadFrom(r io.Reader) (int64, error) {
	return io.Copy(struct{ io.Writer }{b}, r)
}

// lockedWriter lets the two streams of a command write one buffer.
type lockedWriter struct {
	mu *sync.Mutex
	w  io.Writer
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

// ---- the remembered folder ----

func sandboxSettingsPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".clrsig", "local-projects.json"), nil
}

type sandboxSettings struct {
	SandboxFolder string `json:"sandboxFolder"`
}

func loadSandboxFolder() string {
	path, err := sandboxSettingsPath()
	if err != nil {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var saved sandboxSettings
	if json.Unmarshal(data, &saved) != nil {
		return ""
	}
	return saved.SandboxFolder
}

func saveSandboxFolder(dir string) error {
	path, err := sandboxSettingsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(sandboxSettings{SandboxFolder: dir}, "", "  ")
	if err != nil {
		return err
	}
	return atomicWrite(path, data)
}
