package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	osexec "os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
)

const rootSecret = "private-text-that-must-not-leave-the-root"

// B-167 phase 2a (CS-RUN-045): every file an MCP tool is given must lie inside the server's root. Each
// case looks at what the tool returned and at what reached a test server.
func TestMCPToolsReadOnlyInsideTheirRoot(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	base := t.TempDir()
	project := filepath.Join(base, "project")
	outside := filepath.Join(base, "private")
	for _, dir := range []string{project, filepath.Join(project, "requests"), filepath.Join(project, "scenarios"), outside} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	put := func(path, text string) string {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	scenarioText := func(url string) string {
		return "schemaVersion: \"1\"\ntitle: s\nsteps:\n  - label: read\n    request:\n      method: GET\n      url: " + url + "/ping\n"
	}
	specText := "openapi: 3.0.0\ninfo: {title: T, version: '1'}\nservers:\n  - url: " + srv.URL + "\npaths:\n  /ping:\n    get:\n      responses:\n        '200': {description: ok}\n"
	// the same files inside and outside the root; the outside ones also hold something private
	inScenario := put(filepath.Join(project, "s.yaml"), scenarioText(srv.URL))
	outScenario := put(filepath.Join(outside, "s.yaml"), scenarioText(srv.URL)+"# "+rootSecret+"\n")
	inSpec := put(filepath.Join(project, "spec.yaml"), specText)
	outSpec := put(filepath.Join(outside, "spec.yaml"), specText+"# "+rootSecret+"\n")
	inEnv := put(filepath.Join(project, "env.yaml"), "schemaVersion: \"1\"\nname: local\nvariables: []\n")
	outEnv := put(filepath.Join(outside, "env.yaml"), "schemaVersion: \"1\"\nname: "+rootSecret+"\nvariables: []\n")
	// a scenario in the project whose step names a request file by a path that leads out
	put(filepath.Join(outside, "ping.yaml"), "schemaVersion: \"1\"\nmethod: GET\nurl: "+srv.URL+"/ping\n# "+rootSecret+"\n")
	refScenario := put(filepath.Join(project, "scenarios", "ref.yaml"), "schemaVersion: \"1\"\ntitle: ref\nsteps:\n  - label: ref\n    requestRef: ../../private/ping.yaml\n")
	// a scenario in the project that names a spec outside by its own specFile
	specOutScenario := put(filepath.Join(project, "specout.yaml"), scenarioText(srv.URL)[:len("schemaVersion: \"1\"\n")]+"title: s\nspecFile: ../private/spec.yaml\nsteps:\n  - label: read\n    request:\n      method: GET\n      url: "+srv.URL+"/ping\n")

	policy := mcpWritePolicy{root: project}
	call := func(tool string, args map[string]any) (string, error) {
		raw := toJSON(t, args)
		switch tool {
		case "run_scenario":
			return mcpRunScenario(raw, policy)
		case "conform":
			return mcpConform(raw, policy)
		case "diff":
			return mcpDiff(raw, policy)
		default:
			return mcpCoverage(raw, policy)
		}
	}
	reads := func(t *testing.T, tool string, args map[string]any) string {
		t.Helper()
		hits.Store(0)
		out, err := call(tool, args)
		text := out
		if err != nil {
			text += err.Error()
		}
		if strings.Contains(text, rootSecret) {
			t.Errorf("%s leaked the private text:\n%s", tool, text)
		}
		return text
	}
	refused := func(t *testing.T, tool string, args map[string]any) {
		t.Helper()
		text := reads(t, tool, args)
		if !strings.Contains(text, "outside the folder this server may read") || !strings.Contains(text, "--root") {
			t.Errorf("%s should refuse and say how the person can widen the root:\n%s", tool, text)
		}
		if hits.Load() != 0 {
			t.Errorf("%s sent a request although a file was refused", tool)
		}
	}

	t.Run("inside the root everything works", func(t *testing.T) {
		if text := reads(t, "run_scenario", map[string]any{"scenario": inScenario, "envFile": inEnv, "specFile": inSpec}); !strings.Contains(text, "PASSED") {
			t.Errorf("run_scenario inside the root:\n%s", text)
		}
		if text := reads(t, "conform", map[string]any{"spec": inSpec, "envFile": inEnv}); strings.Contains(text, "outside the folder") {
			t.Errorf("conform inside the root:\n%s", text)
		}
		if text := reads(t, "diff", map[string]any{"baseSpec": inSpec, "revisionSpec": inSpec}); !strings.Contains(text, "No changes") {
			t.Errorf("diff inside the root:\n%s", text)
		}
		if text := reads(t, "coverage", map[string]any{"workspace": project}); strings.Contains(text, "outside the folder") {
			t.Errorf("coverage inside the root:\n%s", text)
		}
	})
	t.Run("a relative path inside, with dots, still works", func(t *testing.T) {
		t.Chdir(filepath.Join(project, "scenarios"))
		if text := reads(t, "run_scenario", map[string]any{"scenario": "../s.yaml"}); !strings.Contains(text, "PASSED") {
			t.Errorf("%s", text)
		}
	})

	t.Run("each argument that names a file", func(t *testing.T) {
		refused(t, "run_scenario", map[string]any{"scenario": outScenario})
		refused(t, "run_scenario", map[string]any{"scenario": inScenario, "envFile": outEnv})
		refused(t, "run_scenario", map[string]any{"scenario": inScenario, "specFile": outSpec})
		refused(t, "run_scenario", map[string]any{"scenario": specOutScenario})
		refused(t, "conform", map[string]any{"spec": outSpec})
		refused(t, "conform", map[string]any{"spec": inSpec, "envFile": outEnv})
		refused(t, "diff", map[string]any{"baseSpec": outSpec, "revisionSpec": inSpec})
		refused(t, "diff", map[string]any{"baseSpec": inSpec, "revisionSpec": outSpec})
		refused(t, "coverage", map[string]any{"workspace": outside})
	})
	t.Run("a path with dots that leaves the root", func(t *testing.T) {
		refused(t, "run_scenario", map[string]any{"scenario": filepath.Join(project, "..", "private", "s.yaml")})
		refused(t, "coverage", map[string]any{"workspace": filepath.Join(project, "..")})
	})
	t.Run("a request file named by a step is not read from outside", func(t *testing.T) {
		text := reads(t, "run_scenario", map[string]any{"scenario": refScenario})
		if !strings.Contains(text, "could not be loaded") || hits.Load() != 0 {
			t.Errorf("the outside request file should not load, and nothing should be sent (hits %d):\n%s", hits.Load(), text)
		}
	})
	t.Run("the reason is the same whether the file exists or not", func(t *testing.T) {
		have := reads(t, "run_scenario", map[string]any{"scenario": outScenario})
		missing := reads(t, "run_scenario", map[string]any{"scenario": filepath.Join(outside, "no-such-file.yaml")})
		if strings.ReplaceAll(have, "s.yaml", "X") != strings.ReplaceAll(missing, "no-such-file.yaml", "X") {
			t.Errorf("an agent could tell what exists outside the root:\n%s\n---\n%s", have, missing)
		}
	})
	t.Run("a link that leads out is refused", func(t *testing.T) {
		link := filepath.Join(project, "link")
		if runtime.GOOS == "windows" {
			if out, err := osexec.Command("cmd", "/c", "mklink", "/J", link, outside).CombinedOutput(); err != nil {
				t.Fatalf("mklink: %v %s", err, out)
			}
		} else if err := os.Symlink(outside, link); err != nil {
			t.Fatal(err)
		}
		defer os.Remove(link)
		if data, err := os.ReadFile(filepath.Join(link, "s.yaml")); err != nil || !strings.Contains(string(data), rootSecret) {
			t.Fatalf("the link does not work, so the case would prove nothing: %v", err)
		}
		refused(t, "run_scenario", map[string]any{"scenario": filepath.Join(link, "s.yaml")})
		refused(t, "coverage", map[string]any{"workspace": link})
	})
	t.Run("a spec address is not limited in this phase", func(t *testing.T) {
		text := reads(t, "diff", map[string]any{"baseSpec": srv.URL + "/spec.yaml", "revisionSpec": inSpec})
		if strings.Contains(text, "outside the folder") {
			t.Errorf("an address is not a file:\n%s", text)
		}
	})
}

// The server always has a root: the folder it starts in, or --root. A folder as broad as a home folder is
// refused unless --root names it.
func TestMCPServerStartsWithARootAndRefusesABroadOne(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	project := filepath.Join(home, "project")
	other := filepath.Join(home, "other")
	for _, dir := range []string{project, other} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	start := func(cwd, root string) (*mcpServer, error) {
		t.Chdir(cwd)
		return newMCPServer(nil, false, root, strings.NewReader(""), &bytes.Buffer{})
	}

	srv, err := start(project, "")
	if err != nil || srv.writes.root == "" || filepath.Base(srv.writes.root) != "project" {
		t.Fatalf("started in a project folder: root %q, %v", srv.writes.root, err)
	}
	for name, cwd := range map[string]string{"the home folder": home, "above the home folder": base} {
		if _, err := start(cwd, ""); err == nil || !strings.Contains(err.Error(), "refusing to start") || !strings.Contains(err.Error(), "--root") {
			t.Errorf("started in %s: %v", name, err)
		}
	}
	if srv, err = start(home, other); err != nil || filepath.Base(srv.writes.root) != "other" {
		t.Errorf("--root names the folder: %v", err)
	}
	if srv, err = start(home, home); err != nil || srv.writes.root == "" {
		t.Errorf("--root may name a broad folder on purpose: %v", err)
	}
	if _, err := start(project, filepath.Join(project, "missing")); err == nil || !strings.Contains(err.Error(), "not a folder") {
		t.Errorf("a root that is not there: %v", err)
	}
}

// An agent cannot widen the root: the tool arguments have no field for it.
func TestMCPToolListHasNoWayToChangeTheRoot(t *testing.T) {
	data, err := json.Marshal(mcpToolList())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(data)), "\"root\"") {
		t.Error("a tool takes a root argument: an agent could widen the limit")
	}
}
