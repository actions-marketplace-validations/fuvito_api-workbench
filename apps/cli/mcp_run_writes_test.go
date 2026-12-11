package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/spf13/cobra"
)

// B-167: run_scenario sends a request that can change data only when the person started the server
// with --allow-writes, the call asks for it and no project file forbids it. Otherwise nothing at all
// is sent, so every case counts what reached the server.
type writeProbe struct {
	t   *testing.T
	url string
	dir string
	mu  sync.Mutex
	got []string
}

func newWriteProbe(t *testing.T) *writeProbe {
	p := &writeProbe{t: t, dir: t.TempDir()}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		p.got = append(p.got, r.Method+" "+r.URL.Path)
		p.mu.Unlock()
		if code, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/redirect/")); err == nil {
			http.Redirect(w, r, "/landed", code)
		}
	}))
	t.Cleanup(srv.Close)
	p.url = srv.URL
	t.Chdir(p.dir)
	return p
}

func (p *writeProbe) write(name, text string) string {
	path := filepath.Join(p.dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		p.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(text, "SERVER", p.url)), 0o600); err != nil {
		p.t.Fatal(err)
	}
	return path
}

// scenario writes a scenario whose steps are "METHOD /path" with optional extra step lines.
func (p *writeProbe) scenario(name string, steps ...string) string {
	text := "schemaVersion: \"1\"\ntitle: s\nsteps:\n"
	for i, s := range steps {
		first, extra, _ := strings.Cut(s, "\n")
		method, path, _ := strings.Cut(first, " ")
		text += fmt.Sprintf("  - label: step %d\n    request: {method: %s, url: \"SERVER%s\"}\n", i+1, method, path)
		if extra != "" {
			text += "    " + extra + "\n"
		}
	}
	return p.write(name, text)
}

// call runs run_scenario on a server started with the given arguments.
func (p *writeProbe) call(flag bool, args map[string]any) (sent []string, text string, isErr bool) {
	p.mu.Lock()
	p.got = nil
	p.mu.Unlock()
	policy := mcpWritePolicy{allowed: flag}
	out, err := mcpRunScenario(toJSON(p.t, args), policy)
	if err != nil {
		out = err.Error()
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.got), out, err != nil
}

func TestMCPRunScenarioWriteRule(t *testing.T) {
	p := newWriteProbe(t)
	reads := p.scenario("reads.yaml", "GET /a", "HEAD /b")
	// the write is the last step: nothing before it may be sent either
	writes := p.scenario("writes.yaml", "GET /a", "DELETE /b")
	for _, c := range []struct {
		name            string
		flag, ask       bool
		readOnly        bool
		scenario        string
		runs            bool
		missingContains string
	}{
		{"reads, nothing allowed", false, false, false, reads, true, ""},
		{"reads, read-only project", true, false, true, reads, true, ""},
		{"writes, nothing allowed", false, false, false, writes, false, "--allow-writes"},
		{"writes, flag but not asked", true, false, false, writes, false, "allowWrites"},
		{"writes, asked without flag", false, true, false, writes, false, "--allow-writes"},
		{"writes, read-only project", true, true, true, writes, false, "conform.readOnly"},
		{"reads, asked without flag", false, true, false, reads, false, "--allow-writes"},
		{"reads, asked in a read-only project", true, true, true, reads, false, "conform.readOnly"},
		{"writes, allowed twice", true, true, false, writes, true, ""},
	} {
		_ = os.Remove(filepath.Join(p.dir, "clrsig.yaml"))
		if c.readOnly {
			p.write("clrsig.yaml", "schemaVersion: \"1\"\nconform:\n  readOnly: true\n")
		}
		sent, text, isErr := p.call(c.flag, map[string]any{"scenario": c.scenario, "allowWrites": c.ask})
		if c.runs {
			if isErr || len(sent) != 2 {
				t.Errorf("%s: should run: sent %v\n%s", c.name, sent, text)
			}
			continue
		}
		if !isErr || len(sent) != 0 || !strings.Contains(text, c.missingContains) || !strings.Contains(text, "Nothing was sent") {
			t.Errorf("%s: should be refused: sent %v, error %v\n%s", c.name, sent, isErr, text)
		}
		if c.scenario == writes && !strings.Contains(text, `"step 2" (DELETE)`) {
			t.Errorf("%s: the writing step is not named\n%s", c.name, text)
		}
	}
}

func TestMCPRunScenarioWriteRuleSeesEveryStep(t *testing.T) {
	p := newWriteProbe(t)
	p.write("requests/create.yaml", "schemaVersion: \"1\"\ntitle: c\nmethod: post\nurl: \"SERVER/made\"\n")
	byRef := p.write("scenarios/by-ref.yaml", "schemaVersion: \"1\"\ntitle: s\nsteps:\n  - label: read\n    request: {method: GET, url: \"SERVER/a\"}\n  - label: create\n    requestRef: create.yaml\n")
	skippable := p.scenario("skippable.yaml", "GET /a", "PATCH /b\nfailPolicy: skip")
	other := p.scenario("other.yaml", "OPTIONS /a")
	lower := p.scenario("lower.yaml", "put /a")
	for name, file := range map[string]string{"requestRef, lower case": byRef, "failPolicy skip": skippable, "OPTIONS": other, "lower case inline": lower} {
		if sent, text, isErr := p.call(false, map[string]any{"scenario": file}); !isErr || len(sent) != 0 {
			t.Errorf("%s: sent %v, error %v\n%s", name, sent, isErr, text)
		}
	}
	// a disabled step is never sent, so it does not count
	disabled := p.scenario("disabled.yaml", "GET /a", "DELETE /b\ndisabled: true")
	if sent, text, isErr := p.call(false, map[string]any{"scenario": disabled}); isErr || !slices.Equal(sent, []string{"GET /a"}) {
		t.Errorf("disabled: sent %v, error %v\n%s", sent, isErr, text)
	}
}

// Following a redirect must not turn a read that was allowed into a write.
func TestMCPRunScenarioRedirectsStayReads(t *testing.T) {
	p := newWriteProbe(t)
	for _, method := range []string{"GET", "HEAD"} {
		for _, code := range []int{301, 302, 303, 307, 308} {
			file := p.scenario("redirect.yaml", fmt.Sprintf("%s /redirect/%d", method, code))
			sent, text, isErr := p.call(false, map[string]any{"scenario": file})
			want := []string{fmt.Sprintf("%s /redirect/%d", method, code), method + " /landed"}
			if isErr || !slices.Equal(sent, want) {
				t.Errorf("%s %d: sent %v, want %v\n%s", method, code, sent, want, text)
			}
		}
	}
}

// A project file forbids writes from the folder the server started in, beside the scenario, beside
// the spec, or when named by --config; one that cannot be read forbids them too.
func TestMCPRunScenarioHonoursEveryProjectFile(t *testing.T) {
	const readOnly = "schemaVersion: \"1\"\nconform:\n  readOnly: true\n"
	for name, c := range map[string]struct {
		file, content string
		flags         []string
		refused       bool
	}{
		"none":                {refused: false},
		"where it started":    {file: "start/clrsig.yaml", content: readOnly, refused: true},
		"beside the scenario": {file: "scen/clrsig.yaml", content: readOnly, refused: true},
		"beside the spec":     {file: "specs/clrsig.yaml", content: readOnly, refused: true},
		"named by --config":   {file: "elsewhere/other.yaml", content: readOnly, flags: []string{"--config", "elsewhere/other.yaml"}, refused: true},
		"cannot be read":      {file: "scen/clrsig.yaml", content: "conform: [", refused: true},
		"--no-config":         {file: "scen/clrsig.yaml", content: readOnly, flags: []string{"--no-config"}, refused: false},
	} {
		t.Run(name, func(t *testing.T) {
			p := newWriteProbe(t)
			root := p.dir
			scen := p.scenario("scen/writes.yaml", "POST /a")
			spec := p.write("specs/spec.yaml", "openapi: 3.0.3\ninfo: {title: t, version: \"1\"}\npaths: {}\n")
			p.write("start/keep", "")
			if c.file != "" {
				p.write(c.file, c.content)
			}
			t.Chdir(filepath.Join(root, "start"))
			flags := slices.Clone(c.flags)
			for i := range flags {
				if i > 0 && flags[i-1] == "--config" {
					flags[i] = filepath.Join(root, filepath.FromSlash(flags[i]))
				}
			}
			cmd := &cobra.Command{Use: "mcp"}
			cmd.Flags().String("config", "", "")
			cmd.Flags().Bool("no-config", false, "")
			if err := cmd.ParseFlags(flags); err != nil {
				t.Fatal(err)
			}
			p.got = nil
			text, err := mcpRunScenario(toJSON(t, map[string]any{"scenario": scen, "specFile": spec, "allowWrites": true}), mcpWritePolicy{allowed: true, cmd: cmd})
			if c.refused && (err == nil || len(p.got) != 0) {
				t.Errorf("sent %v, %v\n%s", p.got, err, text)
			}
			if !c.refused && (err != nil || len(p.got) != 1) {
				t.Errorf("should run: sent %v, %v", p.got, err)
			}
		})
	}
}

func toJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
